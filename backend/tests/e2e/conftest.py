"""Shared fixtures. The stack must already be up: `make up migrate` in backend/."""

import os
from collections.abc import Iterator
from datetime import UTC, datetime, timedelta

import httpx
import jwt
import pytest

HOST = os.environ.get("E2E_HOST", "127.0.0.1")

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

# Draft Ed25519 key from docker-compose.yml. Product login is R2; until then
# e2e signs the same stub access JWT that identity would issue.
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


@pytest.fixture(scope="session")
def access_token() -> str:
    return issue_access_token()


@pytest.fixture(scope="session")
def gateway() -> Iterator[httpx.Client]:
    with httpx.Client(base_url=base_url("api-gateway"), timeout=5) as client:
        yield client


@pytest.fixture(scope="session")
def authed(access_token: str) -> Iterator[httpx.Client]:
    headers = {"Authorization": f"Bearer {access_token}"}
    with httpx.Client(base_url=base_url("api-gateway"), timeout=5, headers=headers) as client:
        yield client


@pytest.fixture(scope="session")
def content() -> Iterator[httpx.Client]:
    with httpx.Client(base_url=base_url("content"), timeout=5) as client:
        yield client
