"""FR-14 documents, NFR-4/7/15 visibility, and FR-15 live dated reminder."""

import re
import subprocess
import time
import uuid
from pathlib import Path

import httpx

from conftest import base_url, login

PDF = b"%PDF-1.4 warranty"
OBJECT_ID = re.compile(r"/objects/([0-9a-fA-F-]{36})")
COMPOSE_FILE = Path(__file__).resolve().parents[2] / "docker-compose.yml"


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


def _create_document(
    client: httpx.Client, apartment_id: str, body: dict[str, object]
) -> httpx.Response:
    return client.post(
        f"/v1/apartments/{apartment_id}/documents",
        json=body,
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )


def _wait_document(client: httpx.Client, apartment_id: str, document_id: str) -> dict[str, object]:
    deadline = time.monotonic() + 20
    last = ""
    while time.monotonic() < deadline:
        listed = client.get(f"/v1/apartments/{apartment_id}/documents")
        last = listed.text
        if listed.status_code == 200:
            for row in listed.json()["documents"]:
                if row["id"] == document_id and row.get("status") == "available":
                    assert row.get("object_id"), row
                    return row
        time.sleep(0.3)
    raise AssertionError(f"document {document_id} did not become available: {last}")


def _upload_document(
    client: httpx.Client,
    apartment_id: str,
    *,
    title: str,
    typ: str,
    visibility: str,
    expires_on: str | None = None,
) -> tuple[str, str]:
    body: dict[str, object] = {
        "title": title,
        "type": typ,
        "visibility": visibility,
        "file": {"content_type": "application/pdf", "byte_size": len(PDF)},
    }
    if expires_on is not None:
        body["expires_on"] = expires_on
    created = _create_document(client, apartment_id, body)
    assert created.status_code == 201, created.text
    document_id = str(created.json()["document"]["id"])
    upload = created.json()["upload"]
    object_id = _object_id(upload)
    _put_bytes(upload, PDF)
    done = _complete(client, object_id)
    assert done.status_code == 200, done.text
    assert done.json()["status"] == "committed"
    listed = _wait_document(client, apartment_id, document_id)
    assert listed["object_id"] == object_id
    return document_id, object_id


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


def test_documents_without_token_are_401(gateway: httpx.Client) -> None:
    apartment_id = str(uuid.uuid4())
    listed = gateway.get(f"/v1/apartments/{apartment_id}/documents")
    created = gateway.post(
        f"/v1/apartments/{apartment_id}/documents",
        json={
            "title": "lease",
            "type": "contract",
            "file": {"content_type": "application/pdf", "byte_size": 4},
        },
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )
    assert listed.status_code == 401
    assert created.status_code == 401


def test_shared_pdf_opens_and_own_side_stays_hidden(gateway: httpx.Client) -> None:
    owner = _session_client(gateway)
    tenant = _session_client(gateway)
    try:
        created = _create(owner, "landlord")
        apartment_id = str(created["id"])
        invited = _invite(owner, apartment_id, "counterparty")
        assert invited.status_code == 201, invited.text
        accepted = _accept(tenant, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text

        shared_id, shared_object = _upload_document(
            tenant, apartment_id, title="гарантия", typ="warranty", visibility="both_sides"
        )
        private_id, private_object = _upload_document(
            tenant, apartment_id, title="паспорт", typ="contract", visibility="own_side"
        )
        landlord_id, _landlord_object = _upload_document(
            owner, apartment_id, title="договор", typ="contract", visibility="both_sides"
        )

        opened = owner.get(f"/v1/objects/{shared_object}")
        assert opened.status_code == 200, opened.text
        assert opened.content == PDF

        landlord_list = owner.get(f"/v1/apartments/{apartment_id}/documents")
        tenant_list = tenant.get(f"/v1/apartments/{apartment_id}/documents")
        assert landlord_list.status_code == 200, landlord_list.text
        assert tenant_list.status_code == 200, tenant_list.text
        landlord_ids = {row["id"] for row in landlord_list.json()["documents"]}
        tenant_ids = {row["id"] for row in tenant_list.json()["documents"]}
        assert shared_id in landlord_ids
        assert shared_id in tenant_ids
        assert private_id not in landlord_ids
        assert private_id in tenant_ids

        hidden = owner.get(f"/v1/objects/{private_object}")
        assert hidden.status_code == 403
        assert hidden.json()["error"]["code"] == "not_a_member"

        tenant_delete = tenant.delete(
            f"/v1/apartments/{apartment_id}/documents/{landlord_id}",
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert tenant_delete.status_code == 403, tenant_delete.text
        stayed = owner.get(f"/v1/apartments/{apartment_id}/documents")
        assert landlord_id in {row["id"] for row in stayed.json()["documents"]}

        landlord_delete = owner.delete(
            f"/v1/apartments/{apartment_id}/documents/{shared_id}",
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert landlord_delete.status_code == 204, landlord_delete.text
        after_owner = owner.get(f"/v1/apartments/{apartment_id}/documents")
        after_tenant = tenant.get(f"/v1/apartments/{apartment_id}/documents")
        assert shared_id not in {row["id"] for row in after_owner.json()["documents"]}
        assert shared_id not in {row["id"] for row in after_tenant.json()["documents"]}

        oversized = _create_document(
            tenant,
            apartment_id,
            {
                "title": "too-big",
                "type": "manual",
                "file": {"content_type": "application/pdf", "byte_size": 20_971_521},
            },
        )
        assert oversized.status_code == 400
        assert oversized.json()["error"]["code"] == "bad_request"
    finally:
        owner.close()
        tenant.close()


def test_close_tenant_side_hides_old_generation_documents(gateway: httpx.Client) -> None:
    owner = _session_client(gateway)
    tenant = _session_client(gateway)
    nxt = _session_client(gateway)
    try:
        created = _create(owner, "landlord")
        apartment_id = str(created["id"])
        invited = _invite(owner, apartment_id, "counterparty")
        assert invited.status_code == 201, invited.text
        accepted = _accept(tenant, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text

        shared_id, shared_object = _upload_document(
            tenant, apartment_id, title="общий", typ="contract", visibility="both_sides"
        )
        private_id, private_object = _upload_document(
            tenant, apartment_id, title="личный", typ="manual", visibility="own_side"
        )

        closed = owner.post(
            f"/v1/apartments/{apartment_id}/tenant-side/closure",
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert closed.status_code == 204, closed.text

        departed = tenant.get(f"/v1/apartments/{apartment_id}/documents")
        assert departed.status_code == 403
        landlord = owner.get(f"/v1/apartments/{apartment_id}/documents")
        assert landlord.status_code == 200, landlord.text
        landlord_ids = {row["id"] for row in landlord.json()["documents"]}
        assert shared_id in landlord_ids
        assert private_id not in landlord_ids
        opened = owner.get(f"/v1/objects/{shared_object}")
        assert opened.status_code == 200, opened.text
        hidden = owner.get(f"/v1/objects/{private_object}")
        assert hidden.status_code == 403

        invited_next = _invite(owner, apartment_id, "counterparty")
        assert invited_next.status_code == 201, invited_next.text
        accepted_next = _accept(nxt, str(invited_next.json()["code"]))
        assert accepted_next.status_code == 200, accepted_next.text
        next_list = nxt.get(f"/v1/apartments/{apartment_id}/documents")
        assert next_list.status_code == 200, next_list.text
        next_ids = {row["id"] for row in next_list.json()["documents"]}
        assert shared_id not in next_ids
        assert private_id not in next_ids
        next_shared = nxt.get(f"/v1/objects/{shared_object}")
        assert next_shared.status_code == 403
    finally:
        owner.close()
        tenant.close()
        nxt.close()


def test_live_document_dated_sets_reminder_fourteen_days_before(gateway: httpx.Client) -> None:
    owner = _session_client(gateway)
    try:
        created = _create(owner, "landlord")
        apartment_id = str(created["id"])
        document_id, _object_id = _upload_document(
            owner,
            apartment_id,
            title="гарантия",
            typ="warranty",
            visibility="both_sides",
            expires_on="2026-11-30",
        )
        deadline = time.monotonic() + 20
        due_on = ""
        while time.monotonic() < deadline:
            due_on = _psql_calendar(
                "SELECT due_on FROM tasks WHERE document_id = "
                f"'{document_id}' AND kind = 'document'"
            )
            if due_on == "2026-11-16":
                break
            time.sleep(0.3)
        assert due_on == "2026-11-16"
    finally:
        owner.close()
