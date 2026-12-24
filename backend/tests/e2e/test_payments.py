"""FR-12 monthly payment marker, PDF receipt, and confirmation."""

import re
import time
import uuid
from datetime import UTC, datetime

import httpx

from conftest import base_url, login

PDF = b"%PDF-1.4 receipt"
OBJECT_ID = re.compile(r"/objects/([0-9a-fA-F-]{36})")


def _month() -> str:
    return datetime.now(UTC).strftime("%Y-%m")


def _other_month() -> str:
    now = datetime.now(UTC)
    if now.month == 1:
        return f"{now.year - 1}-12"
    return f"{now.year}-{now.month - 1:02d}"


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


def _object_id(upload: dict[str, object]) -> str:
    match = OBJECT_ID.search(str(upload["url"]))
    assert match, upload
    return match.group(1)


def _put_bytes(upload: dict[str, object], body: bytes) -> None:
    headers = {
        str(k): str(v)
        for k, v in dict(upload.get("headers") or {}).items()
        if str(k).lower() != "content-length"
    }
    resp = httpx.put(str(upload["url"]), content=body, headers=headers, timeout=10)
    assert resp.status_code == 200, resp.text


def _complete(client: httpx.Client, object_id: str) -> httpx.Response:
    return client.post(
        f"/v1/objects/{object_id}/completion",
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )


def _wait_payment(
    client: httpx.Client,
    apartment_id: str,
    month: str,
    *,
    status: str,
    receipt_object_id: str | None = None,
) -> dict[str, object]:
    deadline = time.monotonic() + 20
    last = ""
    while time.monotonic() < deadline:
        got = client.get(f"/v1/apartments/{apartment_id}/payments/{month}")
        last = got.text
        if got.status_code == 200:
            body = got.json()
            receipt_ok = (
                receipt_object_id is None or body.get("receipt_object_id") == receipt_object_id
            )
            if body["status"] == status and receipt_ok:
                return body
        time.sleep(0.3)
    raise AssertionError(f"payment did not reach {status}: {last}")


def _wait_payment_task(
    client: httpx.Client, apartment_id: str, month: str, status: str
) -> dict[str, object]:
    deadline = time.monotonic() + 20
    last = ""
    while time.monotonic() < deadline:
        listed = client.get(f"/v1/apartments/{apartment_id}/tasks", params={"month": month})
        last = listed.text
        if listed.status_code == 200:
            for row in listed.json()["tasks"]:
                if row["kind"] == "payment" and row["status"] == status:
                    return row
        time.sleep(0.3)
    raise AssertionError(f"payment task did not reach {status}: {last}")


def test_payments_without_token_are_401(gateway: httpx.Client) -> None:
    apartment_id = str(uuid.uuid4())
    got = gateway.get(f"/v1/apartments/{apartment_id}/payments/2026-12")
    attached = gateway.post(
        f"/v1/apartments/{apartment_id}/payments/2026-12/receipt",
        json={"content_type": "application/pdf", "byte_size": 4},
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )
    assert got.status_code == 401
    assert attached.status_code == 401
    assert got.json()["error"]["code"] == "unauthorized"


def test_two_sided_receipt_stays_open_until_landlord_confirms(gateway: httpx.Client) -> None:
    owner = _session_client(gateway)
    tenant = _session_client(gateway)
    stranger = _session_client(gateway)
    month = _month()
    other = _other_month()
    try:
        created = _create(owner, "landlord")
        apartment_id = str(created["id"])
        invited = _invite(owner, apartment_id, "counterparty")
        assert invited.status_code == 201, invited.text
        accepted = _accept(tenant, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text

        attached = tenant.post(
            f"/v1/apartments/{apartment_id}/payments/{month}/receipt",
            json={"content_type": "application/pdf", "byte_size": len(PDF)},
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert attached.status_code == 200, attached.text
        upload = attached.json()["upload"]
        object_id = _object_id(upload)
        _put_bytes(upload, PDF)
        done = _complete(tenant, object_id)
        assert done.status_code == 200, done.text
        assert done.json()["status"] == "committed"

        seen = _wait_payment(
            owner, apartment_id, month, status="receipt_attached", receipt_object_id=object_id
        )
        assert seen["month"] == month
        receipt = owner.get(f"/v1/objects/{object_id}")
        assert receipt.status_code == 200, receipt.text
        assert receipt.content == PDF
        assert receipt.headers["content-type"].startswith("application/pdf")

        still_open = _wait_payment_task(owner, apartment_id, month, "open")
        assert still_open["status"] == "open"

        tenant_submit = tenant.post(
            f"/v1/apartments/{apartment_id}/payments/{month}/submission",
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert tenant_submit.status_code == 409, tenant_submit.text

        tenant_confirm = tenant.post(
            f"/v1/apartments/{apartment_id}/payments/{month}/confirmation",
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert tenant_confirm.status_code == 403, tenant_confirm.text
        assert tenant_confirm.json()["error"]["code"] == "cannot_confirm"

        confirmed_other = owner.post(
            f"/v1/apartments/{apartment_id}/payments/{other}/confirmation",
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert confirmed_other.status_code == 200, confirmed_other.text
        assert confirmed_other.json()["status"] == "confirmed"
        _wait_payment_task(owner, apartment_id, other, "closed")

        confirmed = owner.post(
            f"/v1/apartments/{apartment_id}/payments/{month}/confirmation",
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert confirmed.status_code == 200, confirmed.text
        assert confirmed.json()["status"] == "confirmed"
        _wait_payment_task(owner, apartment_id, month, "closed")

        denied = stranger.get(f"/v1/apartments/{apartment_id}/payments/{month}")
        assert denied.status_code == 403
        assert denied.json()["error"]["code"] == "not_a_member"
    finally:
        owner.close()
        tenant.close()
        stranger.close()


def test_one_sided_submit_closes_the_month(gateway: httpx.Client) -> None:
    tenant = _session_client(gateway)
    month = _month()
    try:
        created = _create(tenant, "tenant")
        apartment_id = str(created["id"])
        submitted = tenant.post(
            f"/v1/apartments/{apartment_id}/payments/{month}/submission",
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert submitted.status_code == 200, submitted.text
        assert submitted.json()["status"] == "confirmed"
        _wait_payment_task(tenant, apartment_id, month, "closed")
    finally:
        tenant.close()
