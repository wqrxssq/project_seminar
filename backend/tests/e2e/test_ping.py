import httpx
import pytest

from conftest import SERVICES, base_url


@pytest.mark.parametrize("service", sorted(SERVICES))
def test_every_service_answers_ping(service: str) -> None:
    resp = httpx.get(f"{base_url(service)}/ping", timeout=5)

    assert resp.status_code == 200
    assert resp.json() == {"service": service, "status": "ok"}
