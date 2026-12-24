import uuid

import httpx

from conftest import base_url, buy_premium, login

REQUEST_ID = "X-Request-ID"


def _session_client(gateway: httpx.Client) -> httpx.Client:
    session = login(gateway)
    return httpx.Client(
        base_url=base_url("api-gateway"),
        timeout=5,
        headers={"Authorization": f"Bearer {session['access_token']}"},
    )


def _create(client: httpx.Client, role: str) -> httpx.Response:
    return client.post(
        "/v1/apartments",
        json={"role": role},
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )


def _purchase(client: httpx.Client, receipt: str, store: str = "app_store") -> httpx.Response:
    return client.post(
        "/v1/billing/purchases",
        json={"store": store, "receipt": receipt},
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )


def _invite(client: httpx.Client, apartment_id: str, kind: str) -> httpx.Response:
    return client.post(
        f"/v1/apartments/{apartment_id}/invites",
        json={"kind": kind},
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )


def _accept(client: httpx.Client, code: str) -> httpx.Response:
    return client.post(
        f"/v1/invites/{code}/acceptance",
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )


def test_billing_without_token_is_401(gateway: httpx.Client) -> None:
    entitled = gateway.get("/v1/me/entitlement")
    bought = gateway.post(
        "/v1/billing/purchases",
        json={"store": "app_store", "receipt": "ok:anon"},
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )

    assert entitled.status_code == 401
    assert bought.status_code == 401
    assert entitled.json()["error"]["code"] == "unauthorized"
    assert bought.json()["error"]["code"] == "unauthorized"
    assert entitled.headers[REQUEST_ID]


def test_new_user_is_base_with_monthly_price(gateway: httpx.Client) -> None:
    with _session_client(gateway) as client:
        got = client.get("/v1/me/entitlement")
        assert got.status_code == 200, got.text
        body = got.json()
        assert body["plan"] == "base"
        assert body["apartment_limit"] == 1
        assert 199 <= body["monthly_price_rub"] <= 499


def test_second_apartment_on_base_is_refused(gateway: httpx.Client) -> None:
    with _session_client(gateway) as client:
        first = _create(client, "landlord")
        assert first.status_code == 201, first.text
        first_id = first.json()["id"]

        second = _create(client, "resident")
        assert second.status_code == 403, second.text
        assert second.json()["error"]["code"] == "apartment_limit"

        listed = client.get("/v1/apartments")
        assert listed.status_code == 200
        ids = [item["id"] for item in listed.json()["apartments"]]
        assert ids == [first_id]


def test_sixth_apartment_on_premium_is_refused(gateway: httpx.Client) -> None:
    with _session_client(gateway) as client:
        buy_premium(client)
        created_ids: list[str] = []
        for _ in range(5):
            created = _create(client, "landlord")
            assert created.status_code == 201, created.text
            created_ids.append(str(created.json()["id"]))

        sixth = _create(client, "landlord")
        assert sixth.status_code == 403, sixth.text
        assert sixth.json()["error"]["code"] == "apartment_limit"

        listed = client.get("/v1/apartments")
        ids = {item["id"] for item in listed.json()["apartments"]}
        assert ids == set(created_ids)
        entitled = client.get("/v1/me/entitlement")
        assert entitled.json()["apartment_limit"] == 5


def test_successful_purchase_enables_premium(gateway: httpx.Client) -> None:
    with _session_client(gateway) as owner, _session_client(gateway) as guest:
        created = _create(owner, "landlord")
        assert created.status_code == 201, created.text
        apartment_id = str(created.json()["id"])

        denied = _invite(owner, apartment_id, "same_side")
        assert denied.status_code == 403
        assert denied.json()["error"]["code"] == "premium_required"

        bought = _purchase(owner, f"ok:{uuid.uuid4()}")
        assert bought.status_code == 200, bought.text
        assert bought.json()["plan"] == "premium"
        assert bought.json()["apartment_limit"] == 5

        invited = _invite(owner, apartment_id, "same_side")
        assert invited.status_code == 201, invited.text
        accepted = _accept(guest, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text


def test_refused_receipt_leaves_base(gateway: httpx.Client) -> None:
    with _session_client(gateway) as client:
        refused = _purchase(client, f"refuse:{uuid.uuid4()}", store="google_play")
        assert refused.status_code == 200, refused.text
        assert refused.json()["plan"] == "base"
        assert refused.json()["apartment_limit"] == 1

        entitled = client.get("/v1/me/entitlement")
        assert entitled.json()["plan"] == "base"


def test_reused_receipt_is_conflict(gateway: httpx.Client) -> None:
    receipt = f"ok:{uuid.uuid4()}"
    with _session_client(gateway) as first, _session_client(gateway) as second:
        bought = _purchase(first, receipt)
        assert bought.status_code == 200, bought.text

        reused = _purchase(second, receipt)
        assert reused.status_code == 409, reused.text
        assert reused.json()["error"]["code"] == "conflict"
        entitled = second.get("/v1/me/entitlement")
        assert entitled.json()["plan"] == "base"


def test_tenant_with_landlord_cannot_purchase(gateway: httpx.Client) -> None:
    with _session_client(gateway) as landlord, _session_client(gateway) as tenant:
        created = _create(landlord, "landlord")
        assert created.status_code == 201, created.text
        apartment_id = str(created.json()["id"])
        invited = _invite(landlord, apartment_id, "counterparty")
        assert invited.status_code == 201, invited.text
        accepted = _accept(tenant, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text

        denied = _purchase(tenant, f"ok:{uuid.uuid4()}")
        assert denied.status_code == 403, denied.text
        assert denied.json()["error"]["code"] == "tenant_cannot_purchase"
        entitled = tenant.get("/v1/me/entitlement")
        assert entitled.json()["plan"] == "base"


def test_landlord_premium_opens_tenant_same_side(gateway: httpx.Client) -> None:
    with (
        _session_client(gateway) as landlord,
        _session_client(gateway) as tenant,
        _session_client(gateway) as guest,
    ):
        created = _create(landlord, "landlord")
        assert created.status_code == 201, created.text
        apartment_id = str(created.json()["id"])
        invited = _invite(landlord, apartment_id, "counterparty")
        assert invited.status_code == 201, invited.text
        accepted = _accept(tenant, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text

        denied = _invite(tenant, apartment_id, "same_side")
        assert denied.status_code == 403, denied.text
        assert denied.json()["error"]["code"] == "premium_required"

        bought = _purchase(landlord, f"ok:{uuid.uuid4()}")
        assert bought.status_code == 200, bought.text
        assert bought.json()["plan"] == "premium"

        same = _invite(tenant, apartment_id, "same_side")
        assert same.status_code == 201, same.text
        joined = _accept(guest, str(same.json()["code"]))
        assert joined.status_code == 200, joined.text
        assert joined.json()["role"] == "tenant"
        assert joined.json()["owner"] is False

        entitled = tenant.get("/v1/me/entitlement")
        assert entitled.status_code == 200, entitled.text
        assert entitled.json()["plan"] == "base"
        assert entitled.json()["apartment_limit"] == 1


def test_tenant_without_landlord_can_purchase_and_invite(gateway: httpx.Client) -> None:
    with _session_client(gateway) as owner, _session_client(gateway) as guest:
        created = _create(owner, "tenant")
        assert created.status_code == 201, created.text
        apartment_id = str(created.json()["id"])

        bought = _purchase(owner, f"ok:{uuid.uuid4()}")
        assert bought.status_code == 200, bought.text
        assert bought.json()["plan"] == "premium"

        invited = _invite(owner, apartment_id, "same_side")
        assert invited.status_code == 201, invited.text
        accepted = _accept(guest, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text
        assert accepted.json()["role"] == "tenant"


def test_counterparty_invite_on_base_does_not_need_premium(gateway: httpx.Client) -> None:
    with _session_client(gateway) as landlord, _session_client(gateway) as tenant:
        created = _create(landlord, "landlord")
        assert created.status_code == 201, created.text
        invited = _invite(landlord, str(created.json()["id"]), "counterparty")
        assert invited.status_code == 201, invited.text
        accepted = _accept(tenant, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text
