"""FR-13, FR-15, NFR-9: due-day fake push, type switches, document reminder."""

import subprocess
import time
import uuid
from datetime import UTC, datetime
from pathlib import Path

import httpx
import jwt

from conftest import base_url, login

COMPOSE_FILE = Path(__file__).resolve().parents[2] / "docker-compose.yml"
BACKEND = Path(__file__).resolve().parents[2]


def _session(gateway: httpx.Client) -> tuple[httpx.Client, str]:
    body = login(gateway)
    token = str(body["access_token"])
    client = httpx.Client(
        base_url=base_url("api-gateway"),
        timeout=10,
        headers={"Authorization": f"Bearer {token}"},
    )
    return client, token


def _user_id(token: str) -> str:
    claims = jwt.decode(token, options={"verify_signature": False})
    return str(claims["sub"])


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


def _put_device(client: httpx.Client, token: str) -> None:
    stored = client.put(
        "/v1/me/devices",
        json={"platform": "ios", "push_token": token, "timezone": "UTC"},
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )
    assert stored.status_code == 204, stored.text


def _set_today(day: str) -> None:
    for service in ("calendar", "notification"):
        resp = httpx.post(
            f"{base_url(service)}/debug/today",
            json={"today": day},
            timeout=5,
        )
        assert resp.status_code == 204, resp.text


def _run_due() -> None:
    resp = httpx.post(f"{base_url('calendar')}/debug/due", timeout=60)
    assert resp.status_code == 204, resp.text


def _deliveries() -> list[dict[str, str]]:
    resp = httpx.get(f"{base_url('notification')}/debug/deliveries", timeout=5)
    assert resp.status_code == 200, resp.text
    rows = resp.json()["deliveries"]
    assert isinstance(rows, list)
    return rows


def _wait_delivery(user_id: str, task_id: str, kind: str) -> dict[str, str]:
    deadline = time.monotonic() + 60
    last: list[dict[str, str]] = []
    while time.monotonic() < deadline:
        last = _deliveries()
        for row in last:
            if row["user_id"] == user_id and row["task_id"] == task_id and row["type"] == kind:
                return row
        time.sleep(0.3)
    raise AssertionError(f"no {kind} delivery for {user_id}/{task_id}: {last}")


def _count_deliveries(user_id: str, task_id: str, kind: str) -> int:
    return sum(
        1
        for row in _deliveries()
        if row["user_id"] == user_id and row["task_id"] == task_id and row["type"] == kind
    )


def _list_tasks(client: httpx.Client, apartment_id: str, month: str) -> list[dict[str, object]]:
    listed = client.get(f"/v1/apartments/{apartment_id}/tasks", params={"month": month})
    assert listed.status_code == 200, listed.text
    return listed.json()["tasks"]


def _wait_open_reading(
    client: httpx.Client, apartment_id: str, month: str, meter_id: str
) -> dict[str, object]:
    deadline = time.monotonic() + 20
    last = ""
    while time.monotonic() < deadline:
        listed = client.get(f"/v1/apartments/{apartment_id}/tasks", params={"month": month})
        last = listed.text
        if listed.status_code == 200:
            for row in listed.json()["tasks"]:
                if (
                    row["kind"] == "reading"
                    and row.get("meter_id") == meter_id
                    and row["status"] == "open"
                ):
                    return row
        time.sleep(0.3)
    raise AssertionError(f"reading task missing: {last}")


def _psql_calendar(sql: str) -> str:
    result = subprocess.run(
        [
            "docker",
            "compose",
            "-p",
            "kvartirnik",
            "-f",
            str(COMPOSE_FILE),
            "exec",
            "-T",
            "calendar-db",
            "psql",
            "-U",
            "calendar",
            "-d",
            "calendar",
            "-tAc",
            sql,
        ],
        check=True,
        capture_output=True,
        text=True,
    )
    return result.stdout.strip()


def _notification_logs() -> str:
    return subprocess.check_output(
        [
            "docker",
            "compose",
            "-p",
            "kvartirnik",
            "logs",
            "notification",
            "--no-color",
            "--no-log-prefix",
        ],
        cwd=BACKEND,
        text=True,
    )


def test_preferences_default_on_and_patch_keeps_omitted(gateway: httpx.Client) -> None:
    client, _token = _session(gateway)
    try:
        got = client.get("/v1/me/notification-preferences")
        assert got.status_code == 200, got.text
        assert got.json() == {
            "readings": True,
            "payments": True,
            "maintenance": True,
            "document_deadlines": True,
        }
        patched = client.patch("/v1/me/notification-preferences", json={"payments": False})
        assert patched.status_code == 200, patched.text
        assert patched.json()["payments"] is False
        assert patched.json()["readings"] is True
        again = client.get("/v1/me/notification-preferences")
        assert again.json()["payments"] is False
        assert again.json()["readings"] is True
    finally:
        client.close()


def test_due_day_sends_one_fake_push(gateway: httpx.Client) -> None:
    owner, owner_token = _session(gateway)
    tenant, tenant_token = _session(gateway)
    month = "2026-12"
    due_on = "2026-12-31"
    push_token = f"tok-{uuid.uuid4()}"
    try:
        _set_today("2026-12-24")
        created = _create(owner, "landlord")
        apartment_id = str(created["id"])
        invited = _invite(owner, apartment_id, "counterparty")
        assert invited.status_code == 201, invited.text
        accepted = _accept(tenant, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text

        _put_device(tenant, push_token)
        _put_device(owner, f"tok-{uuid.uuid4()}")

        meter = owner.post(
            f"/v1/apartments/{apartment_id}/meters",
            json={"kind": "electricity"},
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert meter.status_code == 201, meter.text
        meter_id = str(meter.json()["id"])
        reading = _wait_open_reading(owner, apartment_id, month, meter_id)
        payment = next(
            row for row in _list_tasks(owner, apartment_id, month) if row["kind"] == "payment"
        )

        disabled = owner.patch("/v1/me/notification-preferences", json={"payments": False})
        assert disabled.status_code == 200, disabled.text

        _set_today(due_on)
        _run_due()

        tenant_id = _user_id(tenant_token)
        owner_id = _user_id(owner_token)
        reading_push = _wait_delivery(tenant_id, str(reading["id"]), "readings")
        assert reading_push["local_due_day"] == due_on
        _wait_delivery(tenant_id, str(payment["id"]), "payments")
        time.sleep(1)
        assert _count_deliveries(owner_id, str(reading["id"]), "readings") == 0
        assert _count_deliveries(owner_id, str(payment["id"]), "payments") == 0

        logs = _notification_logs()
        assert "dev push dispatched" in logs
        assert push_token not in logs
        assert "push_token" not in logs

        still = _list_tasks(owner, apartment_id, month)
        assert any(row["id"] == payment["id"] and row["status"] == "open" for row in still)

        _set_today("2027-01-01")
        _run_due()
        time.sleep(1)
        assert _count_deliveries(tenant_id, str(reading["id"]), "readings") == 1
        assert _count_deliveries(tenant_id, str(payment["id"]), "payments") == 1
    finally:
        _set_today("")
        owner.close()
        tenant.close()


def _month() -> str:
    return datetime.now(UTC).strftime("%Y-%m")


def _last_day(month: str) -> str:
    year, mon = (int(part) for part in month.split("-"))
    if mon == 12:
        nxt = datetime(year + 1, 1, 1, tzinfo=UTC)
    else:
        nxt = datetime(year, mon + 1, 1, tzinfo=UTC)
    last = datetime.fromtimestamp(nxt.timestamp() - 86400, tz=UTC)
    return f"{last.day:02d}"


def test_payment_due_without_listing_tasks_or_meters(gateway: httpx.Client) -> None:
    owner, owner_token = _session(gateway)
    month = _month()
    due_on = f"{month}-{_last_day(month)}"
    try:
        _set_today(due_on)
        created = _create(owner, "resident")
        apartment_id = str(created["id"])
        _put_device(owner, f"tok-{uuid.uuid4()}")
        _run_due()

        task_id = ""
        deadline = time.monotonic() + 20
        while time.monotonic() < deadline:
            task_id = _psql_calendar(
                "SELECT id FROM tasks WHERE apartment_id = "
                f"'{apartment_id}' AND kind = 'payment' AND month = '{month}'"
            )
            if task_id:
                break
            time.sleep(0.3)
        assert task_id
        _wait_delivery(_user_id(owner_token), task_id, "payments")
    finally:
        _set_today("")
        owner.close()


def test_document_reminder_fourteen_days_before_expiry(gateway: httpx.Client) -> None:
    owner, owner_token = _session(gateway)
    tenant, tenant_token = _session(gateway)
    try:
        _set_today("2026-11-01")
        created = _create(owner, "landlord")
        apartment_id = str(created["id"])
        invited = _invite(owner, apartment_id, "counterparty")
        assert invited.status_code == 201, invited.text
        accepted = _accept(tenant, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text
        _put_device(owner, f"tok-{uuid.uuid4()}")
        _put_device(tenant, f"tok-{uuid.uuid4()}")

        owner_id = _user_id(owner_token)
        tenant_id = _user_id(tenant_token)
        dated_id = str(uuid.uuid4())
        dated = httpx.post(
            f"{base_url('calendar')}/debug/document-dated",
            json={
                "document_id": dated_id,
                "apartment_id": apartment_id,
                "expires_on": "2026-11-30",
                "visibility": "own_side",
                "author_user_id": owner_id,
                "author_role": "landlord",
                "tenant_generation": 1,
                "deleted": False,
            },
            timeout=5,
        )
        assert dated.status_code == 204, dated.text
        due_on = _psql_calendar(
            f"SELECT due_on FROM tasks WHERE document_id = '{dated_id}' AND kind = 'document'"
        )
        assert due_on == "2026-11-16"

        undated_id = str(uuid.uuid4())
        undated = httpx.post(
            f"{base_url('calendar')}/debug/document-dated",
            json={
                "document_id": undated_id,
                "apartment_id": apartment_id,
                "expires_on": "",
                "visibility": "both_sides",
                "author_user_id": owner_id,
                "author_role": "landlord",
                "tenant_generation": 1,
                "deleted": False,
            },
            timeout=5,
        )
        assert undated.status_code == 204, undated.text
        missing = _psql_calendar(f"SELECT count(*) FROM tasks WHERE document_id = '{undated_id}'")
        assert missing == "0"

        task_id = _psql_calendar(
            f"SELECT id FROM tasks WHERE document_id = '{dated_id}' AND kind = 'document'"
        )
        _set_today("2026-11-16")
        _run_due()
        _wait_delivery(owner_id, task_id, "document_deadlines")
        time.sleep(1)
        assert _count_deliveries(tenant_id, task_id, "document_deadlines") == 0
        assert _count_deliveries(owner_id, task_id, "document_deadlines") == 1
    finally:
        _set_today("")
        owner.close()
        tenant.close()


def test_document_reminder_follows_expiry_and_reopens(gateway: httpx.Client) -> None:
    owner, owner_token = _session(gateway)
    try:
        _set_today("2026-11-01")
        created = _create(owner, "landlord")
        apartment_id = str(created["id"])
        owner_id = _user_id(owner_token)
        document_id = str(uuid.uuid4())

        def dated(expires_on: str, deleted: bool) -> None:
            resp = httpx.post(
                f"{base_url('calendar')}/debug/document-dated",
                json={
                    "document_id": document_id,
                    "apartment_id": apartment_id,
                    "expires_on": expires_on,
                    "visibility": "both_sides",
                    "author_user_id": owner_id,
                    "author_role": "landlord",
                    "tenant_generation": 1,
                    "deleted": deleted,
                },
                timeout=5,
            )
            assert resp.status_code == 204, resp.text

        def reminder() -> tuple[str, str, str]:
            row = _psql_calendar(
                "SELECT id || ' ' || due_on || ' ' || status FROM tasks "
                f"WHERE document_id = '{document_id}' AND kind = 'document'"
            )
            task_id, due_on, status = row.split()
            return task_id, due_on, status

        dated("2026-11-30", False)
        task_id, due_on, status = reminder()
        assert due_on == "2026-11-16"
        assert status == "open"

        dated("2026-12-20", False)
        moved_id, due_on, status = reminder()
        assert moved_id == task_id
        assert due_on == "2026-12-06"
        assert status == "open"
        assert (
            _psql_calendar(f"SELECT count(*) FROM tasks WHERE document_id = '{document_id}'") == "1"
        )

        dated("", False)
        closed_id, _, status = reminder()
        assert closed_id == task_id
        assert status == "closed"

        dated("2026-12-20", False)
        reopened_id, due_on, status = reminder()
        assert reopened_id == task_id
        assert due_on == "2026-12-06"
        assert status == "open"
    finally:
        _set_today("")
        owner.close()
