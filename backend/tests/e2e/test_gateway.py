import uuid

import httpx

REQUEST_ID = "X-Request-ID"
IDEMPOTENCY_KEY = "Idempotency-Key"


def test_stories_response_carries_request_id(authed: httpx.Client) -> None:
    resp = authed.get("/v1/stories")

    assert resp.status_code == 200
    assert resp.headers[REQUEST_ID]


def test_valid_request_id_is_echoed(gateway: httpx.Client) -> None:
    resp = gateway.get("/ping", headers={REQUEST_ID: "client-1"})

    assert resp.status_code == 200
    assert resp.headers[REQUEST_ID] == "client-1"


def test_invalid_request_id_is_replaced(gateway: httpx.Client) -> None:
    resp = gateway.get("/ping", headers={REQUEST_ID: "bad id"})

    assert resp.status_code == 200
    echoed = resp.headers[REQUEST_ID]
    assert echoed != "bad id"
    assert echoed


def test_unimplemented_operation_is_501(authed: httpx.Client) -> None:
    resp = authed.get("/v1/landlord/apartments")

    assert resp.status_code == 501
    assert resp.headers["content-type"].startswith("application/json")
    assert resp.json()["error"]["code"] == "not_implemented"
    assert resp.headers[REQUEST_ID]


def test_unknown_path_is_json_404(authed: httpx.Client) -> None:
    resp = authed.get("/v1/stories/")

    assert resp.status_code == 404
    assert resp.headers["content-type"].startswith("application/json")
    assert resp.json()["error"]["code"] == "not_found"


def test_post_ping_is_json_405(gateway: httpx.Client) -> None:
    resp = gateway.post("/ping")

    assert resp.status_code == 405
    assert resp.headers["content-type"].startswith("application/json")
    assert resp.json()["error"]["code"] == "method_not_allowed"
    assert "GET" in resp.headers.get("allow", "")


def test_method_not_allowed_is_json_405(authed: httpx.Client) -> None:
    resp = authed.post("/v1/stories", json={"id": "taxes"})

    assert resp.status_code == 405
    assert resp.headers["content-type"].startswith("application/json")
    assert resp.json()["error"]["code"] == "method_not_allowed"
    assert "GET" in resp.headers.get("allow", "")


def test_invalid_apartment_id_is_400(authed: httpx.Client) -> None:
    resp = authed.get("/v1/apartments/not-a-uuid")

    assert resp.status_code == 400
    assert resp.json()["error"]["code"] == "bad_request"


def test_missing_idempotency_key_is_400(authed: httpx.Client) -> None:
    resp = authed.post("/v1/apartments", json={"role": "resident"})

    assert resp.status_code == 400
    assert resp.json()["error"]["code"] == "bad_request"


def test_idempotency_replay_returns_stored_response(authed: httpx.Client) -> None:
    key = str(uuid.uuid4())
    headers = {IDEMPOTENCY_KEY: key}
    path = f"/v1/apartments/{uuid.uuid4()}/payments/2026-12/receipt"
    first = authed.post(path, json={"content_type": "image/jpeg", "byte_size": 4}, headers=headers)
    second = authed.post(path, json={"content_type": "image/jpeg", "byte_size": 4}, headers=headers)

    assert first.status_code == 501
    assert second.status_code == 501
    assert first.json() == second.json()
    assert first.json()["error"]["code"] == "not_implemented"
    assert first.headers[REQUEST_ID]
    assert second.headers[REQUEST_ID]


def test_idempotency_key_reuse_with_different_body_is_422(authed: httpx.Client) -> None:
    key = str(uuid.uuid4())
    headers = {IDEMPOTENCY_KEY: key}
    path = f"/v1/apartments/{uuid.uuid4()}/payments/2026-12/receipt"
    first = authed.post(path, json={"content_type": "image/jpeg", "byte_size": 4}, headers=headers)
    conflict = authed.post(
        path, json={"content_type": "image/jpeg", "byte_size": 5}, headers=headers
    )

    assert first.status_code == 501
    assert conflict.status_code == 422
    assert conflict.json()["error"]["code"] == "idempotency_key_reused"
    assert conflict.headers[REQUEST_ID]
