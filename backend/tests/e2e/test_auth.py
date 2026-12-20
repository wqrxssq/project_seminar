import uuid
from concurrent.futures import ThreadPoolExecutor

import httpx

from conftest import login, unique_phone, wait_for_sign_in_code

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


def test_request_code_is_accepted_without_token(gateway: httpx.Client) -> None:
    resp = gateway.post("/v1/auth/codes", json={"phone": unique_phone()})

    assert resp.status_code == 202
    assert resp.headers[REQUEST_ID]


def test_request_code_rejects_invalid_phone(gateway: httpx.Client) -> None:
    resp = gateway.post("/v1/auth/codes", json={"phone": "89991234567"})

    assert resp.status_code == 400
    assert resp.json()["error"]["code"] == "bad_request"


def test_phone_login_opens_stories(gateway: httpx.Client) -> None:
    session = login(gateway)
    access = str(session["access_token"])
    assert session["expires_in"] == 900

    stories = gateway.get("/v1/stories", headers={"Authorization": f"Bearer {access}"})
    assert stories.status_code == 200
    assert len(stories.json()["stories"]) == 4


def test_wrong_code_is_401(gateway: httpx.Client) -> None:
    phone = unique_phone()
    requested = gateway.post("/v1/auth/codes", json={"phone": phone})
    assert requested.status_code == 202
    code = wait_for_sign_in_code(phone)
    wrong = "000000" if code != "000000" else "111111"

    resp = gateway.post(
        "/v1/auth/sessions",
        json={"phone": phone, "code": wrong},
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )

    assert resp.status_code == 401
    assert resp.json()["error"]["code"] == "unauthorized"


def test_refresh_rotates_and_rejects_reuse(gateway: httpx.Client) -> None:
    session = login(gateway)
    refresh = str(session["refresh_token"])

    refreshed = gateway.post("/v1/auth/sessions/refresh", json={"refresh_token": refresh})
    assert refreshed.status_code == 200
    new_refresh = refreshed.json()["refresh_token"]
    assert new_refresh != refresh

    reused = gateway.post("/v1/auth/sessions/refresh", json={"refresh_token": refresh})
    assert reused.status_code == 401
    assert reused.json()["error"]["code"] == "unauthorized"

    after_reuse = gateway.post("/v1/auth/sessions/refresh", json={"refresh_token": new_refresh})
    assert after_reuse.status_code == 401


def test_logout_revokes_current_refresh(gateway: httpx.Client) -> None:
    session = login(gateway)
    access = str(session["access_token"])
    refresh = str(session["refresh_token"])

    logout = gateway.delete(
        "/v1/auth/sessions/current",
        headers={"Authorization": f"Bearer {access}"},
    )
    assert logout.status_code == 204

    after = gateway.post("/v1/auth/sessions/refresh", json={"refresh_token": refresh})
    assert after.status_code == 401
    assert after.json()["error"]["code"] == "unauthorized"


def test_put_device_with_product_token(gateway: httpx.Client) -> None:
    session = login(gateway)
    access = str(session["access_token"])

    device = gateway.put(
        "/v1/me/devices",
        json={"platform": "ios", "push_token": "e2e-push"},
        headers={
            "Authorization": f"Bearer {access}",
            "Idempotency-Key": str(uuid.uuid4()),
        },
    )
    assert device.status_code == 204


def test_concurrent_login_issues_one_session(gateway: httpx.Client) -> None:
    phone = unique_phone()
    requested = gateway.post("/v1/auth/codes", json={"phone": phone})
    assert requested.status_code == 202
    code = wait_for_sign_in_code(phone)

    def exchange() -> httpx.Response:
        return gateway.post(
            "/v1/auth/sessions",
            json={"phone": phone, "code": code},
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )

    with ThreadPoolExecutor(max_workers=8) as pool:
        responses = list(pool.map(lambda _: exchange(), range(8)))

    statuses = [resp.status_code for resp in responses]
    assert statuses.count(200) == 1
    assert statuses.count(401) == 7
    assert 500 not in statuses
    winner = next(resp for resp in responses if resp.status_code == 200)
    stories = gateway.get(
        "/v1/stories",
        headers={"Authorization": f"Bearer {winner.json()['access_token']}"},
    )
    assert stories.status_code == 200


def test_concurrent_refresh_rotates_once(gateway: httpx.Client) -> None:
    session = login(gateway)
    refresh = str(session["refresh_token"])

    def rotate() -> httpx.Response:
        return gateway.post("/v1/auth/sessions/refresh", json={"refresh_token": refresh})

    with ThreadPoolExecutor(max_workers=8) as pool:
        responses = list(pool.map(lambda _: rotate(), range(8)))

    statuses = [resp.status_code for resp in responses]
    assert statuses.count(200) == 1
    assert statuses.count(401) == 7
    assert 500 not in statuses


def test_concurrent_wrong_codes_are_401(gateway: httpx.Client) -> None:
    phone = unique_phone()
    requested = gateway.post("/v1/auth/codes", json={"phone": phone})
    assert requested.status_code == 202
    code = wait_for_sign_in_code(phone)
    wrong = "000000" if code != "000000" else "111111"

    def guess() -> httpx.Response:
        return gateway.post(
            "/v1/auth/sessions",
            json={"phone": phone, "code": wrong},
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )

    with ThreadPoolExecutor(max_workers=8) as pool:
        responses = list(pool.map(lambda _: guess(), range(8)))

    statuses = [resp.status_code for resp in responses]
    assert statuses == [401] * 8
    assert 500 not in statuses


def test_login_code_is_not_returned_on_http(gateway: httpx.Client) -> None:
    phone = unique_phone()
    resp = gateway.post("/v1/auth/codes", json={"phone": phone})
    assert resp.status_code == 202
    assert resp.content == b""
    code = wait_for_sign_in_code(phone)
    assert len(code) == 6
    assert code.isdigit()
