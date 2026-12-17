"""Shared fixtures. The stack must already be up: `make up migrate` in backend/."""

import os
from collections.abc import Iterator

import httpx
import pytest

HOST = os.environ.get("E2E_HOST", "127.0.0.1")

# Host ports published by docker-compose.yml.
SERVICES: dict[str, int] = {
    "api-gateway": 8080,
    "identity": 8081,
    "billing": 8082,
    "membership": 8083,
    "passport": 8084,
    "metering": 8085,
    "payments": 8086,
    "documents": 8087,
    "calendar": 8088,
    "history": 8089,
    "media": 8090,
    "notification": 8091,
    "content": 8092,
}


def base_url(service: str) -> str:
    return f"http://{HOST}:{SERVICES[service]}"


@pytest.fixture(scope="session")
def content() -> Iterator[httpx.Client]:
    with httpx.Client(base_url=base_url("content"), timeout=5) as client:
        yield client
