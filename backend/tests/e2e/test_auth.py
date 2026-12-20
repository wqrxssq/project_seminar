import httpx

REQUEST_ID = "X-Request-ID"


def test_stories_without_token_are_401(gateway: httpx.Client) -> None:
    resp = gateway.get("/v1/stories")

    assert resp.status_code == 401
    assert resp.headers["content-type"].startswith("application/json")
    assert resp.json()["error"]["code"] == "unauthorized"
    assert resp.headers[REQUEST_ID]


def test_stories_with_invalid_token_are_401(gateway: httpx.Client) -> None:
    resp = gateway.get("/v1/stories", headers={"Authorization": "Bearer not-a-jwt"})

    assert resp.status_code == 401
    assert resp.json()["error"]["code"] == "unauthorized"


def test_protected_unimplemented_without_token_is_401(gateway: httpx.Client) -> None:
    resp = gateway.get("/v1/apartments")

    assert resp.status_code == 401
    assert resp.json()["error"]["code"] == "unauthorized"


def test_ping_stays_public(gateway: httpx.Client) -> None:
    resp = gateway.get("/ping")

    assert resp.status_code == 200
    assert resp.json() == {"service": "api-gateway", "status": "ok"}


def test_public_auth_post_stays_unimplemented_without_token(gateway: httpx.Client) -> None:
    resp = gateway.post("/v1/auth/codes", json={"phone": "+79991234567"})

    assert resp.status_code == 501
    assert resp.json()["error"]["code"] == "not_implemented"
