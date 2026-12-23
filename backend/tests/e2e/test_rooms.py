import uuid

import httpx

from conftest import base_url, login

REQUEST_ID = "X-Request-ID"


def _session_client(gateway: httpx.Client) -> httpx.Client:
    session = login(gateway)
    return httpx.Client(
        base_url=base_url("api-gateway"),
        timeout=5,
        headers={"Authorization": f"Bearer {session['access_token']}"},
    )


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


def _add_room(client: httpx.Client, apartment_id: str, name: str) -> httpx.Response:
    return client.post(
        f"/v1/apartments/{apartment_id}/rooms",
        json={"name": name},
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )


def _add_appliance(
    client: httpx.Client, apartment_id: str, name: str, room_id: str | None
) -> httpx.Response:
    return client.post(
        f"/v1/apartments/{apartment_id}/appliances",
        json={"name": name, "room_id": room_id},
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )


def test_rooms_without_token_are_401(gateway: httpx.Client) -> None:
    apartment_id = str(uuid.uuid4())
    created = gateway.post(
        f"/v1/apartments/{apartment_id}/rooms",
        json={"name": "Кухня"},
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )
    appliance = gateway.post(
        f"/v1/apartments/{apartment_id}/appliances",
        json={"name": "Плита"},
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )

    assert created.status_code == 401
    assert appliance.status_code == 401
    assert created.json()["error"]["code"] == "unauthorized"
    assert created.headers[REQUEST_ID]


def test_landlord_room_and_appliance_visible_to_tenant(gateway: httpx.Client) -> None:
    owner = _session_client(gateway)
    tenant = _session_client(gateway)
    try:
        created = _create(owner, "landlord")
        apartment_id = str(created["id"])
        invited = _invite(owner, apartment_id, "counterparty")
        assert invited.status_code == 201, invited.text
        accepted = _accept(tenant, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text

        room = _add_room(owner, apartment_id, "Кухня")
        assert room.status_code == 201, room.text
        assert room.json()["name"] == "Кухня"
        room_id = str(room.json()["id"])

        appliance = _add_appliance(owner, apartment_id, "Плита", room_id)
        assert appliance.status_code == 201, appliance.text
        assert appliance.json()["room_id"] == room_id

        seen = tenant.get(f"/v1/apartments/{apartment_id}")
        assert seen.status_code == 200, seen.text
        body = seen.json()
        assert body["rooms"] == [{"id": room_id, "name": "Кухня"}]
        assert body["appliances"][0]["name"] == "Плита"
        assert body["appliances"][0]["room_id"] == room_id

        renamed = tenant.patch(
            f"/v1/apartments/{apartment_id}/rooms/{room_id}",
            json={"name": "Столовая"},
        )
        assert renamed.status_code == 200, renamed.text
        moved = tenant.patch(
            f"/v1/apartments/{apartment_id}/appliances/{appliance.json()['id']}",
            json={"name": "Плита", "room_id": None},
        )
        assert moved.status_code == 200, moved.text
        assert moved.json()["room_id"] is None

        landlord = owner.get(f"/v1/apartments/{apartment_id}")
        assert landlord.status_code == 200, landlord.text
        assert landlord.json()["rooms"][0]["name"] == "Столовая"
        assert landlord.json()["appliances"][0]["room_id"] is None
    finally:
        owner.close()
        tenant.close()


def test_stranger_cannot_write_rooms(gateway: httpx.Client) -> None:
    owner = _session_client(gateway)
    stranger = _session_client(gateway)
    try:
        created = _create(owner, "landlord")
        apartment_id = str(created["id"])

        denied = _add_room(stranger, apartment_id, "Кухня")
        assert denied.status_code == 403
        assert denied.json()["error"]["code"] == "not_a_member"

        missing = _add_room(stranger, str(uuid.uuid4()), "Кухня")
        assert missing.status_code == 404
        assert missing.json()["error"]["code"] == "not_found"
    finally:
        owner.close()
        stranger.close()


def test_appliance_without_room_sits_on_apartment(gateway: httpx.Client) -> None:
    owner = _session_client(gateway)
    try:
        created = _create(owner, "resident")
        apartment_id = str(created["id"])
        appliance = _add_appliance(owner, apartment_id, "Пылесос", None)
        assert appliance.status_code == 201, appliance.text
        assert appliance.json()["room_id"] is None

        opened = owner.get(f"/v1/apartments/{apartment_id}")
        assert opened.status_code == 200, opened.text
        assert opened.json()["appliances"][0]["name"] == "Пылесос"
        assert opened.json()["appliances"][0]["room_id"] is None
    finally:
        owner.close()
