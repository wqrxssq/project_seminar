"""FR-17 landlord month board assembled by the gateway."""

import uuid
from datetime import UTC, datetime

import httpx

from conftest import base_url, buy_premium, login


def _month() -> str:
    return datetime.now(UTC).strftime("%Y-%m")


def _session_client(gateway: httpx.Client) -> httpx.Client:
    session = login(gateway)
    return httpx.Client(
        base_url=base_url("api-gateway"),
        timeout=10,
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


def _add_meter(client: httpx.Client, apartment_id: str) -> str:
    added = client.post(
        f"/v1/apartments/{apartment_id}/meters",
        json={"kind": "electricity"},
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )
    assert added.status_code == 201, added.text
    return str(added.json()["id"])


def _put_reading(client: httpx.Client, apartment_id: str, meter_id: str, month: str) -> None:
    saved = client.put(
        f"/v1/apartments/{apartment_id}/meters/{meter_id}/readings/{month}",
        json={"value": 12.5, "read_on": f"{month}-01"},
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )
    assert saved.status_code == 200, saved.text
    assert saved.json()["reading"]["status"] == "committed"


def _board(client: httpx.Client) -> dict[str, dict[str, object]]:
    listed = client.get("/v1/landlord/apartments")
    assert listed.status_code == 200, listed.text
    rows = listed.json()["apartments"]
    return {str(row["apartment_id"]): row for row in rows}


def test_landlord_apartments_without_token_are_401(gateway: httpx.Client) -> None:
    listed = gateway.get("/v1/landlord/apartments")

    assert listed.status_code == 401
    assert listed.json()["error"]["code"] == "unauthorized"


def test_landlord_board_lists_two_managed_apartments_and_hides_tenant_only(
    gateway: httpx.Client,
) -> None:
    owner = _session_client(gateway)
    tenant_a = _session_client(gateway)
    tenant_b = _session_client(gateway)
    other = _session_client(gateway)
    month = _month()
    try:
        buy_premium(owner)
        first = _create(owner, "landlord")
        first_id = str(first["id"])
        invited_a = _invite(owner, first_id, "counterparty")
        assert invited_a.status_code == 201, invited_a.text
        accepted_a = _accept(tenant_a, str(invited_a.json()["code"]))
        assert accepted_a.status_code == 200, accepted_a.text
        meter_a = _add_meter(owner, first_id)
        _put_reading(tenant_a, first_id, meter_a, month)
        confirmed = owner.post(
            f"/v1/apartments/{first_id}/payments/{month}/confirmation",
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert confirmed.status_code == 200, confirmed.text
        assert confirmed.json()["status"] == "confirmed"

        second = _create(owner, "landlord")
        second_id = str(second["id"])
        invited_b = _invite(owner, second_id, "counterparty")
        assert invited_b.status_code == 201, invited_b.text
        accepted_b = _accept(tenant_b, str(invited_b.json()["code"]))
        assert accepted_b.status_code == 200, accepted_b.text
        _add_meter(owner, second_id)

        tenant_home = _create(other, "landlord")
        tenant_home_id = str(tenant_home["id"])
        invited_owner = _invite(other, tenant_home_id, "counterparty")
        assert invited_owner.status_code == 201, invited_owner.text
        accepted_owner = _accept(owner, str(invited_owner.json()["code"]))
        assert accepted_owner.status_code == 200, accepted_owner.text
        assert accepted_owner.json()["role"] == "tenant"

        resident = _create(owner, "resident")
        resident_id = str(resident["id"])

        rows = _board(owner)
        assert set(rows) == {first_id, second_id, resident_id}
        assert tenant_home_id not in rows

        assert rows[first_id]["role"] == "landlord"
        assert rows[first_id]["month"] == month
        assert rows[first_id]["readings_complete"] is True
        assert rows[first_id]["payment_confirmed"] is True

        assert rows[second_id]["role"] == "landlord"
        assert rows[second_id]["month"] == month
        assert rows[second_id]["readings_complete"] is False
        assert rows[second_id]["payment_confirmed"] is False

        assert rows[resident_id]["role"] == "resident"
        assert rows[resident_id]["month"] == month
        assert rows[resident_id]["readings_complete"] is True
        assert rows[resident_id]["payment_confirmed"] is False

        bad = owner.get("/v1/landlord/apartments", params={"month": "2026-13"})
        assert bad.status_code == 400
        assert bad.json()["error"]["code"] == "bad_request"
    finally:
        owner.close()
        tenant_a.close()
        tenant_b.close()
        other.close()
