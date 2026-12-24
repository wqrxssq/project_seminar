"""Shared fixtures. The stack must already be up: `make up migrate` in backend/."""

import json
import os
import subprocess
import time
import uuid
from collections.abc import Iterator
from datetime import UTC, datetime, timedelta
from pathlib import Path

import httpx
import jwt
import pytest

HOST = os.environ.get("E2E_HOST", "127.0.0.1")
BACKEND = Path(__file__).resolve().parents[2]

# Host ports published by docker-compose.yml.
SERVICES: dict[str, int] = {
    "api-gateway": 8080,
    "identity": 18081,
    "billing": 18082,
    "membership": 18083,
    "passport": 18084,
    "metering": 18085,
    "payments": 18086,
    "documents": 18087,
    "calendar": 18088,
    "history": 18089,
    "media": 18090,
    "notification": 18091,
    "content": 18092,
}

# Draft Ed25519 key from docker-compose.yml. Isolated JWT cases still sign a
# stub access token; product login is the default for authed calls.
STUB_JWT_PRIVATE_KEY = os.environ.get(
    "JWT_PRIVATE_KEY",
    """-----BEGIN PRIVATE KEY-----
MC4CAQAwBQYDK2VwBCIEIBqeRehZy3Us9D43Fagm6Ofwr8KZFDFWoIlYY9jJjmS0
-----END PRIVATE KEY-----
""",
)
STUB_USER_ID = "11111111-1111-4111-8111-111111111111"


def base_url(service: str) -> str:
    return f"http://{HOST}:{SERVICES[service]}"


def issue_access_token() -> str:
    now = datetime.now(UTC)
    return jwt.encode(
        {
            "iss": "kvartirnik",
            "sub": STUB_USER_ID,
            "iat": now,
            "exp": now + timedelta(minutes=15),
        },
        STUB_JWT_PRIVATE_KEY,
        algorithm="EdDSA",
    )


def unique_phone() -> str:
    return f"+7999{uuid.uuid4().int % 10_000_000:07d}"


def buy_premium(client: httpx.Client, store: str = "app_store") -> dict[str, object]:
    bought = client.post(
        "/v1/billing/purchases",
        json={"store": store, "receipt": f"ok:{uuid.uuid4()}"},
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )
    assert bought.status_code == 200, bought.text
    body = bought.json()
    assert body["plan"] == "premium"
    return body


def _log_payload(line: str) -> dict[str, object] | None:
    start = line.find("{")
    if start < 0:
        return None
    try:
        payload = json.loads(line[start:])
    except json.JSONDecodeError:
        return None
    if not isinstance(payload, dict):
        return None
    return payload


def wait_for_sign_in_code(phone: str, timeout: float = 15) -> str:
    deadline = time.monotonic() + timeout
    while time.monotonic() < deadline:
        logs = subprocess.check_output(
            [
                "docker",
                "compose",
                "-p",
                "kvartirnik",
                "logs",
                "identity",
                "--no-color",
                "--no-log-prefix",
            ],
            cwd=BACKEND,
            text=True,
        )
        found = ""
        for line in logs.splitlines():
            if "dev sms dispatched" not in line:
                continue
            payload = _log_payload(line)
            if payload is None:
                continue
            if payload.get("msg") == "dev sms dispatched" and payload.get("phone") == phone:
                found = str(payload.get("code", ""))
        if found:
            return found
        time.sleep(0.3)
    raise AssertionError(f"no dev sms code for {phone}")


def login(client: httpx.Client, phone: str | None = None) -> dict[str, object]:
    phone = phone or unique_phone()
    requested = client.post("/v1/auth/codes", json={"phone": phone})
    assert requested.status_code == 202, requested.text
    code = wait_for_sign_in_code(phone)
    created = client.post(
        "/v1/auth/sessions",
        json={"phone": phone, "code": code},
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )
    assert created.status_code == 200, created.text
    body = created.json()
    body["phone"] = phone
    body["code"] = code
    return body


@pytest.fixture(scope="session")
def access_token() -> str:
    return issue_access_token()


@pytest.fixture(scope="session")
def gateway() -> Iterator[httpx.Client]:
    with httpx.Client(base_url=base_url("api-gateway"), timeout=5) as client:
        yield client


@pytest.fixture(scope="session")
def product_session(gateway: httpx.Client) -> dict[str, object]:
    return login(gateway)


@pytest.fixture(scope="session")
def authed(product_session: dict[str, object]) -> Iterator[httpx.Client]:
    headers = {"Authorization": f"Bearer {product_session['access_token']}"}
    with httpx.Client(base_url=base_url("api-gateway"), timeout=5, headers=headers) as client:
        yield client


@pytest.fixture(scope="session")
def content() -> Iterator[httpx.Client]:
    with httpx.Client(base_url=base_url("content"), timeout=5) as client:
        yield client
