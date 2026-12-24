"""FR-11 month tasks from meter, reading, payment, and maintenance facts."""

import time
import uuid
from datetime import UTC, datetime

import httpx

from conftest import base_url, login

REQUEST_ID = "X-Request-ID"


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


def _add_meter(client: httpx.Client, apartment_id: str, body: dict[str, str]) -> httpx.Response:
    return client.post(
        f"/v1/apartments/{apartment_id}/meters",
        json=body,
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )


def _list_tasks(
    client: httpx.Client, apartment_id: str, month: str | None = None
) -> httpx.Response:
    params = {"month": month} if month else None
    return client.get(f"/v1/apartments/{apartment_id}/tasks", params=params)


def _wait_tasks(
    client: httpx.Client,
    apartment_id: str,
    *,
    month: str,
    predicate,
) -> list[dict[str, object]]:
    deadline = time.monotonic() + 20
    last = ""
    while time.monotonic() < deadline:
        listed = _list_tasks(client, apartment_id, month)
        last = listed.text
        if listed.status_code == 200:
            tasks = listed.json()["tasks"]
            if predicate(tasks):
                return tasks
        time.sleep(0.3)
    raise AssertionError(f"calendar tasks did not match: {last}")


def _open_readings(tasks: list[dict[str, object]]) -> list[dict[str, object]]:
    return [row for row in tasks if row["kind"] == "reading" and row["status"] == "open"]


def test_tasks_without_token_are_401(gateway: httpx.Client) -> None:
    apartment_id = str(uuid.uuid4())
    listed = gateway.get(f"/v1/apartments/{apartment_id}/tasks")
    created = gateway.post(
        f"/v1/apartments/{apartment_id}/tasks",
        json={"title": "boiler", "due_on": "2026-12-15"},
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )

    assert listed.status_code == 401
    assert created.status_code == 401
    assert listed.json()["error"]["code"] == "unauthorized"
    assert listed.headers[REQUEST_ID]


def test_unknown_and_foreign_apartments(gateway: httpx.Client) -> None:
    owner = _session_client(gateway)
    stranger = _session_client(gateway)
    try:
        created = _create(owner, "resident")
        apartment_id = str(created["id"])

        bad = owner.get("/v1/apartments/not-a-uuid/tasks")
        assert bad.status_code == 400
        assert bad.json()["error"]["code"] == "bad_request"

        missing = owner.get(f"/v1/apartments/{uuid.uuid4()}/tasks")
        assert missing.status_code == 404
        assert missing.json()["error"]["code"] == "not_found"

        denied = stranger.get(f"/v1/apartments/{apartment_id}/tasks")
        assert denied.status_code == 403
        assert denied.json()["error"]["code"] == "not_a_member"
    finally:
        owner.close()
        stranger.close()


def test_two_meters_close_only_the_submitted_reading(gateway: httpx.Client) -> None:
    owner = _session_client(gateway)
    tenant = _session_client(gateway)
    month = _month()
    try:
        created = _create(owner, "landlord")
        apartment_id = str(created["id"])
        invited = _invite(owner, apartment_id, "counterparty")
        assert invited.status_code == 201, invited.text
        accepted = _accept(tenant, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text

        first = _add_meter(owner, apartment_id, {"kind": "electricity"})
        second = _add_meter(owner, apartment_id, {"kind": "cold_water"})
        assert first.status_code == 201, first.text
        assert second.status_code == 201, second.text
        first_id = str(first.json()["id"])
        second_id = str(second.json()["id"])

        tasks = _wait_tasks(
            owner,
            apartment_id,
            month=month,
            predicate=lambda rows: (
                {row.get("meter_id") for row in _open_readings(rows)} == {first_id, second_id}
            ),
        )
        payments = [row for row in tasks if row["kind"] == "payment"]
        assert len(payments) == 1
        assert payments[0]["status"] == "open"

        put = tenant.put(
            f"/v1/apartments/{apartment_id}/meters/{first_id}/readings/{month}",
            json={"value": 12.5, "read_on": f"{month}-02"},
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert put.status_code == 200, put.text

        after = _wait_tasks(
            owner,
            apartment_id,
            month=month,
            predicate=lambda rows: (
                {row.get("meter_id") for row in _open_readings(rows)} == {second_id}
            ),
        )
        closed = [
            row for row in after if row["kind"] == "reading" and row.get("meter_id") == first_id
        ]
        assert closed
        assert closed[0]["status"] == "closed"
        assert any(row["kind"] == "payment" and row["status"] == "open" for row in after)
    finally:
        owner.close()
        tenant.close()


def test_one_side_keeps_the_payment_task_open(gateway: httpx.Client) -> None:
    owner = _session_client(gateway)
    month = _month()
    try:
        created = _create(owner, "resident")
        apartment_id = str(created["id"])
        listed = _list_tasks(owner, apartment_id, month)
        assert listed.status_code == 200, listed.text
        payments = [row for row in listed.json()["tasks"] if row["kind"] == "payment"]
        assert len(payments) == 1
        assert payments[0]["status"] == "open"
        assert payments[0]["due_on"] == f"{month}-{_last_day(month)}"
    finally:
        owner.close()


def test_maintenance_is_visible_to_both_sides(gateway: httpx.Client) -> None:
    owner = _session_client(gateway)
    tenant = _session_client(gateway)
    month = _month()
    due_on = f"{month}-15"
    try:
        created = _create(owner, "landlord")
        apartment_id = str(created["id"])
        invited = _invite(owner, apartment_id, "counterparty")
        assert invited.status_code == 201, invited.text
        accepted = _accept(tenant, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text

        added = owner.post(
            f"/v1/apartments/{apartment_id}/tasks",
            json={"title": "boiler", "due_on": due_on},
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert added.status_code == 201, added.text
        assert added.json()["kind"] == "maintenance"
        assert added.json()["due_on"] == due_on

        landlord = _list_tasks(owner, apartment_id, month)
        other = _list_tasks(tenant, apartment_id, month)
        assert landlord.status_code == 200, landlord.text
        assert other.status_code == 200, other.text
        assert any(
            row["kind"] == "maintenance"
            and row.get("title") == "boiler"
            and row["due_on"] == due_on
            for row in landlord.json()["tasks"]
        )
        assert any(
            row["kind"] == "maintenance"
            and row.get("title") == "boiler"
            and row["due_on"] == due_on
            for row in other.json()["tasks"]
        )
    finally:
        owner.close()
        tenant.close()


def test_payment_settled_closes_the_month_task(gateway: httpx.Client) -> None:
    owner = _session_client(gateway)
    month = _month()
    try:
        created = _create(owner, "resident")
        apartment_id = str(created["id"])
        listed = _list_tasks(owner, apartment_id, month)
        assert listed.status_code == 200, listed.text
        settled = httpx.post(
            f"{base_url('calendar')}/debug/payment-settled",
            json={"apartment_id": apartment_id, "month": month},
            timeout=5,
        )
        assert settled.status_code == 204, settled.text
        after = _list_tasks(owner, apartment_id, month)
        assert after.status_code == 200, after.text
        payments = [row for row in after.json()["tasks"] if row["kind"] == "payment"]
        assert len(payments) == 1
        assert payments[0]["status"] == "closed"
    finally:
        owner.close()


def test_departed_tenant_cannot_list_tasks(gateway: httpx.Client) -> None:
    owner = _session_client(gateway)
    tenant = _session_client(gateway)
    month = _month()
    try:
        created = _create(owner, "landlord")
        apartment_id = str(created["id"])
        invited = _invite(owner, apartment_id, "counterparty")
        assert invited.status_code == 201, invited.text
        accepted = _accept(tenant, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text

        closed = owner.post(
            f"/v1/apartments/{apartment_id}/tenant-side/closure",
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert closed.status_code == 204, closed.text

        departed = _list_tasks(tenant, apartment_id, month)
        assert departed.status_code == 403
        assert departed.json()["error"]["code"] == "not_a_member"

        remaining = _list_tasks(owner, apartment_id, month)
        assert remaining.status_code == 200, remaining.text
        assert any(row["kind"] == "payment" for row in remaining.json()["tasks"])
    finally:
        owner.close()
        tenant.close()


def _last_day(month: str) -> str:
    year, mon = (int(part) for part in month.split("-"))
    if mon == 12:
        nxt = datetime(year + 1, 1, 1, tzinfo=UTC)
    else:
        nxt = datetime(year, mon + 1, 1, tzinfo=UTC)
    last = datetime.fromtimestamp(nxt.timestamp() - 86400, tz=UTC)
    return f"{last.day:02d}"
