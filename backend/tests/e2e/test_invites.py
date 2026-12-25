import uuid

import httpx
import jwt

from conftest import base_url, buy_premium, login

REQUEST_ID = "X-Request-ID"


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


def _preview(client: httpx.Client, code: str) -> httpx.Response:
    return client.get(f"/v1/invites/{code}")


def _expire(code: str) -> None:
    expired = httpx.post(
        f"{base_url('membership')}/debug/invites/expire",
        json={"code": code},
        timeout=5,
    )
    assert expired.status_code == 204, expired.text


def test_invite_routes_without_token_are_401(gateway: httpx.Client) -> None:
    apartment_id = str(uuid.uuid4())
    created = gateway.post(
        f"/v1/apartments/{apartment_id}/invites",
        json={"kind": "counterparty"},
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )
    previewed = gateway.get("/v1/invites/some-code")
    accepted = gateway.post(
        "/v1/invites/some-code/acceptance",
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )
    transferred = gateway.post(
        f"/v1/apartments/{apartment_id}/ownership",
        json={"user_id": str(uuid.uuid4())},
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )
    removed = gateway.delete(
        f"/v1/apartments/{apartment_id}/members/{uuid.uuid4()}",
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )

    assert created.status_code == 401
    assert previewed.status_code == 401
    assert accepted.status_code == 401
    assert transferred.status_code == 401
    assert removed.status_code == 401
    assert created.json()["error"]["code"] == "unauthorized"
    assert created.headers[REQUEST_ID]


def test_counterparty_invite_accept_replay_and_cross_side(gateway: httpx.Client) -> None:
    owner, _ = _session_client(gateway)
    guest, _ = _session_client(gateway)
    try:
        apartment = _create(owner, "landlord")
        apartment_id = str(apartment["id"])

        invited = _invite(owner, apartment_id, "counterparty")
        assert invited.status_code == 201, invited.text
        body = invited.json()
        assert body["kind"] == "counterparty"
        assert "apartment_id" not in body
        code = str(body["code"])
        assert body["url"] == f"kvartirnik://invites/{code}"

        preview = _preview(guest, code)
        assert preview.status_code == 200, preview.text
        preview_body = preview.json()
        assert preview_body["apartment_id"] == apartment_id
        assert preview_body["role"] == "tenant"
        assert preview_body["kind"] == "counterparty"
        assert "members" not in preview_body
        assert "rooms" not in preview_body
        still_out = guest.get(f"/v1/apartments/{apartment_id}")
        assert still_out.status_code == 403

        missing = _preview(guest, "missing-invite-code")
        assert missing.status_code == 404, missing.text

        accepted = _accept(guest, code)
        assert accepted.status_code == 200, accepted.text
        assert accepted.json()["apartment_id"] == apartment_id
        assert accepted.json()["role"] == "tenant"
        assert accepted.json()["owner"] is True

        opened = guest.get(f"/v1/apartments/{apartment_id}")
        assert opened.status_code == 200
        assert opened.json()["role"] == "tenant"

        replay = _accept(guest, code)
        assert replay.status_code == 200, replay.text
        members = guest.get(f"/v1/apartments/{apartment_id}").json()["members"]
        assert len(members) == 2

        landlord_invite = _invite(guest, apartment_id, "counterparty")
        assert landlord_invite.status_code == 201, landlord_invite.text
        refused = _accept(guest, str(landlord_invite.json()["code"]))
        assert refused.status_code == 409
        still = guest.get(f"/v1/apartments/{apartment_id}")
        assert still.json()["role"] == "tenant"
    finally:
        owner.close()
        guest.close()


def test_expired_invite_does_not_change_membership(gateway: httpx.Client) -> None:
    owner, _ = _session_client(gateway)
    guest, _ = _session_client(gateway)
    try:
        apartment = _create(owner, "landlord")
        apartment_id = str(apartment["id"])
        invited = _invite(owner, apartment_id, "counterparty")
        assert invited.status_code == 201, invited.text
        code = str(invited.json()["code"])
        _expire(code)

        preview = _preview(guest, code)
        assert preview.status_code == 410, preview.text
        assert preview.json()["error"]["code"] == "invite_expired"
        assert "apartment_id" not in preview.json()

        accepted = _accept(guest, code)
        assert accepted.status_code == 410, accepted.text
        assert accepted.json()["error"]["code"] == "invite_expired"

        denied = guest.get(f"/v1/apartments/{apartment_id}")
        assert denied.status_code == 403
        assert denied.json()["error"]["code"] == "not_a_member"
    finally:
        owner.close()
        guest.close()


def test_live_in_tenant_invite_converts_inviter(gateway: httpx.Client) -> None:
    owner, _ = _session_client(gateway)
    guest, _ = _session_client(gateway)
    try:
        apartment = _create(owner, "resident")
        apartment_id = str(apartment["id"])
        invited = _invite(owner, apartment_id, "counterparty")
        assert invited.status_code == 201, invited.text

        accepted = _accept(guest, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text
        assert accepted.json()["role"] == "tenant"
        assert accepted.json()["owner"] is True

        inviter = owner.get(f"/v1/apartments/{apartment_id}")
        assert inviter.status_code == 200
        assert inviter.json()["role"] == "landlord"
        roles = {member["role"] for member in inviter.json()["members"]}
        assert roles == {"landlord", "tenant"}
    finally:
        owner.close()
        guest.close()


def test_same_side_invite_requires_premium_on_base(gateway: httpx.Client) -> None:
    owner, _ = _session_client(gateway)
    guest, _ = _session_client(gateway)
    try:
        apartment = _create(owner, "landlord")
        apartment_id = str(apartment["id"])
        invited = _invite(owner, apartment_id, "same_side")
        assert invited.status_code == 403, invited.text
        assert invited.json()["error"]["code"] == "premium_required"

        opened = owner.get(f"/v1/apartments/{apartment_id}")
        assert len(opened.json()["members"]) == 1
        denied = guest.get(f"/v1/apartments/{apartment_id}")
        assert denied.status_code == 403
    finally:
        owner.close()
        guest.close()


def test_same_side_invite_joins_on_premium(gateway: httpx.Client) -> None:
    owner, owner_token = _session_client(gateway)
    guest, _ = _session_client(gateway)
    try:
        buy_premium(owner)
        first = _create(owner, "landlord")
        second = _create(owner, "tenant")

        invited = _invite(owner, str(first["id"]), "same_side")
        assert invited.status_code == 201, invited.text
        accepted = _accept(guest, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text
        assert accepted.json()["role"] == "landlord"
        assert accepted.json()["owner"] is False

        opened = guest.get(f"/v1/apartments/{first['id']}")
        assert opened.status_code == 200
        hidden = guest.get(f"/v1/apartments/{second['id']}")
        assert hidden.status_code == 403

        transfer = guest.post(
            f"/v1/apartments/{first['id']}/ownership",
            json={"user_id": _user_id(owner_token)},
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert transfer.status_code == 403
        remove = guest.delete(
            f"/v1/apartments/{first['id']}/members/{_user_id(owner_token)}",
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert remove.status_code == 403
    finally:
        owner.close()
        guest.close()


def test_owner_transfer_and_co_member_removal(gateway: httpx.Client) -> None:
    owner, owner_token = _session_client(gateway)
    guest, guest_token = _session_client(gateway)
    try:
        apartment = _create(owner, "landlord")
        apartment_id = str(apartment["id"])
        buy_premium(owner)
        invited = _invite(owner, apartment_id, "same_side")
        assert invited.status_code == 201, invited.text
        accepted = _accept(guest, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text

        transferred = owner.post(
            f"/v1/apartments/{apartment_id}/ownership",
            json={"user_id": _user_id(guest_token)},
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert transferred.status_code == 204, transferred.text

        members = {
            member["user_id"]: member
            for member in owner.get(f"/v1/apartments/{apartment_id}").json()["members"]
        }
        assert members[_user_id(guest_token)]["owner"] is True
        assert members[_user_id(owner_token)]["owner"] is False

        stale = owner.post(
            f"/v1/apartments/{apartment_id}/ownership",
            json={"user_id": _user_id(guest_token)},
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert stale.status_code == 403

        closed = guest.delete(
            f"/v1/apartments/{apartment_id}/members/{_user_id(owner_token)}",
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert closed.status_code == 204, closed.text
        denied = owner.get(f"/v1/apartments/{apartment_id}")
        assert denied.status_code == 403
        assert denied.json()["error"]["code"] == "not_a_member"
        still = guest.get(f"/v1/apartments/{apartment_id}")
        assert still.status_code == 200
    finally:
        owner.close()
        guest.close()
