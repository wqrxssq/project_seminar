"""FR-16 Premium history feed, replacements, maintenance, and close tenant side."""

import time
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


def _wait_history(client: httpx.Client, apartment_id: str, predicate) -> list[dict[str, object]]:
    deadline = time.monotonic() + 20
    last = ""
    while time.monotonic() < deadline:
        listed = client.get(f"/v1/apartments/{apartment_id}/history")
        last = listed.text
        if listed.status_code == 200:
            entries = listed.json()["entries"]
            if predicate(entries):
                return entries
        time.sleep(0.3)
    raise AssertionError(f"history did not match: {last}")


def test_history_without_token_is_401(gateway: httpx.Client) -> None:
    listed = gateway.get(f"/v1/apartments/{uuid.uuid4()}/history")
    assert listed.status_code == 401
    assert listed.json()["error"]["code"] == "unauthorized"


def test_base_plan_history_is_premium_required(gateway: httpx.Client) -> None:
    owner = _session_client(gateway)
    try:
        created = _create(owner, "landlord")
        apartment_id = str(created["id"])
        listed = owner.get(f"/v1/apartments/{apartment_id}/history")
        assert listed.status_code == 403, listed.text
        assert listed.json()["error"]["code"] == "premium_required"
    finally:
        owner.close()


def test_premium_history_keeps_replacement_after_tenant_close(gateway: httpx.Client) -> None:
    owner = _session_client(gateway)
    tenant = _session_client(gateway)
    nxt = _session_client(gateway)
    month = _month()
    due_on = f"{month}-15"
    try:
        buy_premium(owner)
        created = _create(owner, "landlord")
        apartment_id = str(created["id"])
        invited = _invite(owner, apartment_id, "counterparty")
        assert invited.status_code == 201, invited.text
        accepted = _accept(tenant, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text

        appliance = owner.post(
            f"/v1/apartments/{apartment_id}/appliances",
            json={"name": "котёл"},
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert appliance.status_code == 201, appliance.text
        appliance_id = str(appliance.json()["id"])

        replaced = owner.post(
            f"/v1/apartments/{apartment_id}/appliances/{appliance_id}/replacement",
            json={"name": "новый котёл"},
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert replaced.status_code == 200, replaced.text
        assert replaced.json()["id"] == appliance_id

        patched = owner.patch(
            f"/v1/apartments/{apartment_id}/appliances/{appliance_id}",
            json={"name": "правка"},
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert patched.status_code == 200, patched.text

        task = owner.post(
            f"/v1/apartments/{apartment_id}/tasks",
            json={"title": "чистка", "due_on": due_on},
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert task.status_code == 201, task.text
        completed = owner.post(
            f"/v1/apartments/{apartment_id}/tasks/{task.json()['id']}/completion",
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert completed.status_code == 200, completed.text
        assert completed.json()["status"] == "closed"

        confirmed = owner.post(
            f"/v1/apartments/{apartment_id}/payments/{month}/confirmation",
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert confirmed.status_code == 200, confirmed.text

        entries = _wait_history(
            owner,
            apartment_id,
            lambda rows: (
                {row["kind"] for row in rows}
                >= {"appliance_replaced", "maintenance_completed", "payment_settled"}
            ),
        )
        texts = {row["kind"]: row.get("text") for row in entries}
        assert texts["appliance_replaced"] == "Замена техники: новый котёл"
        assert texts["maintenance_completed"] == "Обслуживание: чистка"
        assert texts["payment_settled"] == f"Платёж {month} подтверждён"
        assert "Замена техники: правка" not in {row.get("text") for row in entries}

        closed = owner.post(
            f"/v1/apartments/{apartment_id}/tenant-side/closure",
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert closed.status_code == 204, closed.text

        departed = tenant.get(f"/v1/apartments/{apartment_id}/history")
        assert departed.status_code == 403
        assert departed.json()["error"]["code"] == "not_a_member"

        kept = owner.get(f"/v1/apartments/{apartment_id}/history")
        assert kept.status_code == 200, kept.text
        kept_texts = {row.get("text") for row in kept.json()["entries"]}
        assert "Замена техники: новый котёл" in kept_texts

        invited_next = _invite(owner, apartment_id, "counterparty")
        assert invited_next.status_code == 201, invited_next.text
        accepted_next = _accept(nxt, str(invited_next.json()["code"]))
        assert accepted_next.status_code == 200, accepted_next.text
        next_feed = nxt.get(f"/v1/apartments/{apartment_id}/history")
        assert next_feed.status_code == 200, next_feed.text
        next_texts = {row.get("text") for row in next_feed.json()["entries"]}
        assert "Замена техники: новый котёл" in next_texts
    finally:
        owner.close()
        tenant.close()
        nxt.close()
