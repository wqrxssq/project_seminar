"""Shared fixtures. The stack must already be up: `make up migrate` in backend/."""

import os
from collections.abc import Iterator

import httpx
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


def base_url(service: str) -> str:
    return f"http://{HOST}:{SERVICES[service]}"


@pytest.fixture(scope="session")
def gateway() -> Iterator[httpx.Client]:
    with httpx.Client(base_url=base_url("api-gateway"), timeout=5) as client:
        yield client


@pytest.fixture(scope="session")
def content() -> Iterator[httpx.Client]:
    with httpx.Client(base_url=base_url("content"), timeout=5) as client:
        yield client
