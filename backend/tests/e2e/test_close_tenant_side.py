import uuid

import httpx
import jwt

from conftest import base_url, login


def _session_client(gateway: httpx.Client) -> tuple[httpx.Client, str]:
    session = login(gateway)
    token = str(session["access_token"])
    client = httpx.Client(
        base_url=base_url("api-gateway"),
        timeout=5,
        headers={"Authorization": f"Bearer {token}"},
    )
    return client, token


def _user_id(token: str) -> str:
    payload = jwt.decode(token, options={"verify_signature": False})
    return str(payload["sub"])


def _create(client: httpx.Client, role: str) -> dict[str, object]:
    created = client.post(
        "/v1/apartments",
        json={"role": role},
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )
    assert created.status_code == 201, created.text
    return created.json()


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


def _close(client: httpx.Client, apartment_id: str) -> httpx.Response:
    return client.post(
        f"/v1/apartments/{apartment_id}/tenant-side/closure",
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )


def _grant_premium(user_id: str) -> None:
    granted = httpx.post(
        f"{base_url('membership')}/debug/premium",
        json={"user_id": user_id},
        timeout=5,
    )
    assert granted.status_code == 204, granted.text


def _generation(apartment_id: str) -> int:
    resp = httpx.get(
        f"{base_url('membership')}/debug/apartments/{apartment_id}/tenant-generation",
        timeout=5,
    )
    assert resp.status_code == 200, resp.text
    return int(resp.json()["tenant_generation"])


def test_close_tenant_side_without_token_is_401(gateway: httpx.Client) -> None:
    resp = gateway.post(
        f"/v1/apartments/{uuid.uuid4()}/tenant-side/closure",
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )
    assert resp.status_code == 401
    assert resp.json()["error"]["code"] == "unauthorized"


def test_owner_closes_tenant_side(gateway: httpx.Client) -> None:
    owner, _owner_token = _session_client(gateway)
    tenant, _tenant_token = _session_client(gateway)
    try:
        created = _create(owner, "landlord")
        apartment_id = str(created["id"])
        invited = _invite(owner, apartment_id, "counterparty")
        assert invited.status_code == 201, invited.text
        accepted = _accept(tenant, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text
        assert _generation(apartment_id) == 1

        room = owner.post(
            f"/v1/apartments/{apartment_id}/rooms",
            json={"name": "Кухня"},
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert room.status_code == 201, room.text
        appliance = owner.post(
            f"/v1/apartments/{apartment_id}/appliances",
            json={"name": "Плита", "room_id": room.json()["id"]},
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert appliance.status_code == 201, appliance.text

        closed = _close(owner, apartment_id)
        assert closed.status_code == 204, closed.text

        denied = tenant.get(f"/v1/apartments/{apartment_id}")
        assert denied.status_code == 403
        assert denied.json()["error"]["code"] == "not_a_member"

        opened = owner.get(f"/v1/apartments/{apartment_id}")
        assert opened.status_code == 200, opened.text
        members = opened.json()["members"]
        assert len(members) == 1
        assert members[0]["role"] == "landlord"
        assert _generation(apartment_id) == 2

        replay = _close(owner, apartment_id)
        assert replay.status_code == 204, replay.text
        assert _generation(apartment_id) == 2

        opened = owner.get(f"/v1/apartments/{apartment_id}")
        assert opened.status_code == 200, opened.text
        assert opened.json()["rooms"][0]["name"] == "Кухня"
        assert opened.json()["appliances"][0]["room_id"] == room.json()["id"]

        denied_room = tenant.post(
            f"/v1/apartments/{apartment_id}/rooms",
            json={"name": "Зал"},
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert denied_room.status_code == 403
        assert denied_room.json()["error"]["code"] == "not_a_member"
    finally:
        owner.close()
        tenant.close()


def test_non_owner_landlord_cannot_close_tenant_side(gateway: httpx.Client) -> None:
    owner, owner_token = _session_client(gateway)
    coowner, _coowner_token = _session_client(gateway)
    tenant, _tenant_token = _session_client(gateway)
    try:
        created = _create(owner, "landlord")
        apartment_id = str(created["id"])
        _grant_premium(_user_id(owner_token))

        same = _invite(owner, apartment_id, "same_side")
        assert same.status_code == 201, same.text
        joined = _accept(coowner, str(same.json()["code"]))
        assert joined.status_code == 200, joined.text

        invited = _invite(owner, apartment_id, "counterparty")
        assert invited.status_code == 201, invited.text
        accepted = _accept(tenant, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text

        denied = _close(coowner, apartment_id)
        assert denied.status_code == 403
        still = tenant.get(f"/v1/apartments/{apartment_id}")
        assert still.status_code == 200, still.text
        assert _generation(apartment_id) == 1
    finally:
        owner.close()
        coowner.close()
        tenant.close()


def test_tenant_cannot_close_tenant_side(gateway: httpx.Client) -> None:
    owner, _owner_token = _session_client(gateway)
    tenant, _tenant_token = _session_client(gateway)
    try:
        created = _create(owner, "landlord")
        apartment_id = str(created["id"])
        invited = _invite(owner, apartment_id, "counterparty")
        assert invited.status_code == 201, invited.text
        accepted = _accept(tenant, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text

        denied = _close(tenant, apartment_id)
        assert denied.status_code == 403
        still = tenant.get(f"/v1/apartments/{apartment_id}")
        assert still.status_code == 200, still.text
        landlord = owner.get(f"/v1/apartments/{apartment_id}")
        assert landlord.status_code == 200, landlord.text
        assert _generation(apartment_id) == 1
    finally:
        owner.close()
        tenant.close()


def test_new_invite_after_close_joins_next_generation(gateway: httpx.Client) -> None:
    owner, _owner_token = _session_client(gateway)
    first, _first_token = _session_client(gateway)
    second, _second_token = _session_client(gateway)
    try:
        created = _create(owner, "landlord")
        apartment_id = str(created["id"])
        invited = _invite(owner, apartment_id, "counterparty")
        assert invited.status_code == 201, invited.text
        accepted = _accept(first, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text

        closed = _close(owner, apartment_id)
        assert closed.status_code == 204, closed.text
        stale = _accept(first, str(invited.json()["code"]))
        assert stale.status_code == 404

        nxt = _invite(owner, apartment_id, "counterparty")
        assert nxt.status_code == 201, nxt.text
        joined = _accept(second, str(nxt.json()["code"]))
        assert joined.status_code == 200, joined.text
        assert joined.json()["role"] == "tenant"
        assert joined.json()["owner"] is True

        opened = second.get(f"/v1/apartments/{apartment_id}")
        assert opened.status_code == 200, opened.text
        departed = first.get(f"/v1/apartments/{apartment_id}")
        assert departed.status_code == 403
        assert _generation(apartment_id) == 2
    finally:
        owner.close()
        first.close()
        second.close()
