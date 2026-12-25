import base64
import json
import uuid
from datetime import UTC, datetime, timedelta

import httpx
import jwt

from conftest import base_url, buy_premium, login

REQUEST_ID = "X-Request-ID"
NOTIFY_SECRET = "billing-notify-draft"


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
        assert body["expires_at"] is None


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
        _assert_monthly_expiry(str(bought.json()["expires_at"]))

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
        assert refused.json()["expires_at"] is None

        entitled = client.get("/v1/me/entitlement")
        assert entitled.json()["plan"] == "base"
        assert entitled.json()["expires_at"] is None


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


def _assert_monthly_expiry(raw: str) -> None:
    expires = datetime.fromisoformat(raw)
    now = datetime.now(UTC)
    assert now + timedelta(days=27) <= expires <= now + timedelta(days=32)


def _user_id(client: httpx.Client) -> str:
    token = client.headers["Authorization"].removeprefix("Bearer ")
    payload = jwt.decode(token, options={"verify_signature": False})
    return str(payload["sub"])


def _expire(user_id: str) -> None:
    expired = httpx.post(
        f"{base_url('billing')}/debug/entitlements/expire",
        json={"user_id": user_id},
        timeout=5,
    )
    assert expired.status_code == 204, expired.text


def _apple_note(receipt: str, kind: str, note_id: str) -> dict[str, str]:
    inner = json.dumps(
        {"notificationUUID": note_id, "notificationType": kind, "receipt": receipt},
        separators=(",", ":"),
    )
    return {"signedPayload": inner}


def _google_note(receipt: str, kind: int, message_id: str) -> dict[str, object]:
    inner = json.dumps(
        {"subscriptionNotification": {"notificationType": kind, "purchaseToken": receipt}},
        separators=(",", ":"),
    )
    data = base64.b64encode(inner.encode()).decode()
    return {"message": {"data": data, "messageId": message_id}}


def _notify(
    gateway: httpx.Client,
    path: str,
    body: dict[str, object] | dict[str, str],
    secret: str | None,
) -> httpx.Response:
    headers: dict[str, str] = {}
    if secret is not None:
        headers["X-Store-Notify-Secret"] = secret
    return gateway.post(path, json=body, headers=headers)


def test_store_notification_without_secret_is_401(gateway: httpx.Client) -> None:
    with _session_client(gateway) as client:
        receipt = f"ok:{uuid.uuid4()}"
        bought = _purchase(client, receipt)
        assert bought.status_code == 200, bought.text
        before = bought.json()["expires_at"]

        denied = _notify(
            gateway,
            "/v1/billing/notifications/app-store",
            _apple_note(receipt, "DID_RENEW", str(uuid.uuid4())),
            None,
        )
        assert denied.status_code == 401, denied.text
        assert denied.json()["error"]["code"] == "unauthorized"

        wrong = _notify(
            gateway,
            "/v1/billing/notifications/google-play",
            _google_note(receipt, 2, str(uuid.uuid4())),
            "other-secret",
        )
        assert wrong.status_code == 401, wrong.text

        entitled = client.get("/v1/me/entitlement")
        assert entitled.json()["plan"] == "premium"
        assert entitled.json()["expires_at"] == before


def test_app_store_renewal_extends_expiry_once(gateway: httpx.Client) -> None:
    with _session_client(gateway) as client:
        receipt = f"ok:{uuid.uuid4()}"
        bought = _purchase(client, receipt)
        assert bought.status_code == 200, bought.text
        first = datetime.fromisoformat(str(bought.json()["expires_at"]))
        note_id = str(uuid.uuid4())

        renewed = _notify(
            gateway,
            "/v1/billing/notifications/app-store",
            _apple_note(receipt, "DID_RENEW", note_id),
            NOTIFY_SECRET,
        )
        assert renewed.status_code == 204, renewed.text

        entitled = client.get("/v1/me/entitlement")
        assert entitled.status_code == 200, entitled.text
        second = datetime.fromisoformat(str(entitled.json()["expires_at"]))
        assert entitled.json()["plan"] == "premium"
        assert second > first

        replay = _notify(
            gateway,
            "/v1/billing/notifications/app-store",
            _apple_note(receipt, "DID_RENEW", note_id),
            NOTIFY_SECRET,
        )
        assert replay.status_code == 204, replay.text
        again = client.get("/v1/me/entitlement")
        assert again.json()["expires_at"] == entitled.json()["expires_at"]


def test_google_play_renewal_and_revocation(gateway: httpx.Client) -> None:
    with _session_client(gateway) as client:
        receipt = f"ok:{uuid.uuid4()}"
        bought = _purchase(client, receipt, store="google_play")
        assert bought.status_code == 200, bought.text
        first = datetime.fromisoformat(str(bought.json()["expires_at"]))

        renewed = _notify(
            gateway,
            "/v1/billing/notifications/google-play",
            _google_note(receipt, 2, str(uuid.uuid4())),
            NOTIFY_SECRET,
        )
        assert renewed.status_code == 204, renewed.text
        entitled = client.get("/v1/me/entitlement")
        second = datetime.fromisoformat(str(entitled.json()["expires_at"]))
        assert entitled.json()["plan"] == "premium"
        assert second > first

        revoked = _notify(
            gateway,
            "/v1/billing/notifications/google-play",
            _google_note(receipt, 12, str(uuid.uuid4())),
            NOTIFY_SECRET,
        )
        assert revoked.status_code == 204, revoked.text
        gone = client.get("/v1/me/entitlement")
        assert gone.json()["plan"] == "base"
        assert gone.json()["apartment_limit"] == 1
        assert gone.json()["expires_at"] is None


def test_unknown_receipt_notification_does_not_grant_premium(gateway: httpx.Client) -> None:
    with _session_client(gateway) as client:
        ignored = _notify(
            gateway,
            "/v1/billing/notifications/app-store",
            _apple_note(f"ok:{uuid.uuid4()}", "DID_RENEW", str(uuid.uuid4())),
            NOTIFY_SECRET,
        )
        assert ignored.status_code == 204, ignored.text
        entitled = client.get("/v1/me/entitlement")
        assert entitled.json()["plan"] == "base"
        assert entitled.json()["expires_at"] is None


def test_expired_premium_keeps_apartments_and_drops_features(gateway: httpx.Client) -> None:
    with _session_client(gateway) as owner:
        receipt = f"ok:{uuid.uuid4()}"
        bought = _purchase(owner, receipt)
        assert bought.status_code == 200, bought.text

        first = _create(owner, "landlord")
        assert first.status_code == 201, first.text
        first_id = str(first.json()["id"])
        second = _create(owner, "landlord")
        assert second.status_code == 201, second.text
        second_id = str(second.json()["id"])

        _expire(_user_id(owner))

        entitled = owner.get("/v1/me/entitlement")
        assert entitled.status_code == 200, entitled.text
        assert entitled.json()["plan"] == "base"
        assert entitled.json()["apartment_limit"] == 1
        assert entitled.json()["expires_at"] is None

        listed = owner.get("/v1/apartments")
        assert listed.status_code == 200, listed.text
        ids = {item["id"] for item in listed.json()["apartments"]}
        assert ids == {first_id, second_id}

        opened = owner.get(f"/v1/apartments/{first_id}")
        assert opened.status_code == 200, opened.text

        third = _create(owner, "landlord")
        assert third.status_code == 403, third.text
        assert third.json()["error"]["code"] == "apartment_limit"

        same = _invite(owner, first_id, "same_side")
        assert same.status_code == 403, same.text
        assert same.json()["error"]["code"] == "premium_required"

        history = owner.get(f"/v1/apartments/{first_id}/history")
        assert history.status_code == 403, history.text
        assert history.json()["error"]["code"] == "premium_required"


def test_app_store_revoke_returns_base(gateway: httpx.Client) -> None:
    with _session_client(gateway) as client:
        receipt = f"ok:{uuid.uuid4()}"
        bought = _purchase(client, receipt)
        assert bought.status_code == 200, bought.text

        revoked = _notify(
            gateway,
            "/v1/billing/notifications/app-store",
            _apple_note(receipt, "REVOKE", str(uuid.uuid4())),
            NOTIFY_SECRET,
        )
        assert revoked.status_code == 204, revoked.text
        entitled = client.get("/v1/me/entitlement")
        assert entitled.json()["plan"] == "base"
        assert entitled.json()["expires_at"] is None
