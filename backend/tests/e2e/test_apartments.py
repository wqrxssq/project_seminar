import uuid

import httpx

from conftest import base_url, login

REQUEST_ID = "X-Request-ID"


def _authed(gateway: httpx.Client) -> httpx.Client:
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


def test_apartments_without_token_are_401(gateway: httpx.Client) -> None:
    listed = gateway.get("/v1/apartments")
    created = gateway.post(
        "/v1/apartments",
        json={"role": "resident"},
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )
    opened = gateway.get(f"/v1/apartments/{uuid.uuid4()}")

    assert listed.status_code == 401
    assert created.status_code == 401
    assert opened.status_code == 401
    assert listed.json()["error"]["code"] == "unauthorized"
    assert created.json()["error"]["code"] == "unauthorized"
    assert opened.json()["error"]["code"] == "unauthorized"
    assert listed.headers[REQUEST_ID]


def test_create_apartment_rejects_bad_body(authed: httpx.Client) -> None:
    unknown = authed.post(
        "/v1/apartments",
        json={"role": "AAA"},
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )
    empty = authed.post(
        "/v1/apartments",
        content=b"",
        headers={
            "Idempotency-Key": str(uuid.uuid4()),
            "Content-Type": "application/json",
        },
    )

    assert unknown.status_code == 400
    assert unknown.json()["error"]["code"] == "bad_request"
    assert empty.status_code == 400
    assert empty.json()["error"]["code"] == "bad_request"


def test_create_list_get_empty_passport(gateway: httpx.Client) -> None:
    with _authed(gateway) as client:
        for role in ("landlord", "tenant", "resident"):
            created = _create(client, role)
            assert created.status_code == 201, created.text
            body = created.json()
            assert body["role"] == role
            assert body["status"] == "active"
            assert body["rooms"] == []
            assert body["appliances"] == []
            assert len(body["members"]) == 1
            assert body["members"][0]["role"] == role
            assert body["members"][0]["owner"] is True
            if role == "resident":
                assert all(member["role"] != "tenant" for member in body["members"])

            listed = client.get("/v1/apartments")
            assert listed.status_code == 200
            ids = {item["id"] for item in listed.json()["apartments"]}
            assert body["id"] in ids

            opened = client.get(f"/v1/apartments/{body['id']}")
            assert opened.status_code == 200
            assert opened.json()["id"] == body["id"]
            assert opened.json()["role"] == role


def test_stranger_cannot_open_apartment(gateway: httpx.Client) -> None:
    with _authed(gateway) as owner, _authed(gateway) as stranger:
        created = _create(owner, "landlord")
        assert created.status_code == 201, created.text
        apartment_id = created.json()["id"]

        denied = stranger.get(f"/v1/apartments/{apartment_id}")
        assert denied.status_code == 403
        assert denied.json()["error"]["code"] == "not_a_member"

        missing = stranger.get(f"/v1/apartments/{uuid.uuid4()}")
        assert missing.status_code == 404
        assert missing.json()["error"]["code"] == "not_found"


def test_rooms_stay_unimplemented(authed: httpx.Client) -> None:
    resp = authed.post(
        f"/v1/apartments/{uuid.uuid4()}/rooms",
        json={"name": "Кухня"},
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )

    assert resp.status_code == 501
    assert resp.json()["error"]["code"] == "not_implemented"
