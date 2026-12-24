"""FR-9 meters and FR-10 monthly readings, including photo upload."""

import hashlib
import subprocess
import time
import uuid
from pathlib import Path

import httpx

from conftest import base_url, login

REQUEST_ID = "X-Request-ID"
JPEG = bytes([0xFF, 0xD8, 0xFF, 0x01])
PNG = bytes([0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A])
PDF = b"%PDF"
OVERWRITE = b"%PDF-1.4 overwrite"
MONTH = "2026-12"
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


def _add_meter(client: httpx.Client, apartment_id: str, body: dict[str, str]) -> httpx.Response:
    return client.post(
        f"/v1/apartments/{apartment_id}/meters",
        json=body,
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )


def _put_reading(
    client: httpx.Client,
    apartment_id: str,
    meter_id: str,
    body: dict[str, object],
) -> httpx.Response:
    return client.put(
        f"/v1/apartments/{apartment_id}/meters/{meter_id}/readings/{MONTH}",
        json=body,
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )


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


def _wait_reading(
    client: httpx.Client,
    apartment_id: str,
    meter_id: str,
    *,
    value: float,
    photo_object_id: str | None = None,
) -> dict[str, object]:
    deadline = time.monotonic() + 15
    last = ""
    while time.monotonic() < deadline:
        got = client.get(f"/v1/apartments/{apartment_id}/meters/{meter_id}/readings/{MONTH}")
        last = got.text
        if got.status_code == 200:
            body = got.json()
            photo_ok = photo_object_id is None or body.get("photo_object_id") == photo_object_id
            if body["status"] == "committed" and body["value"] == value and photo_ok:
                return body
        time.sleep(0.3)
    raise AssertionError(f"reading did not commit: {last}")


def _psql_metering(sql: str) -> str:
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
            "metering-db",
            "psql",
            "-U",
            "metering",
            "-d",
            "metering",
            "-tAc",
            sql,
        ],
        check=True,
        capture_output=True,
        text=True,
    )
    return result.stdout.strip()


def _wait_published(event_type: str, meter_id: str) -> None:
    deadline = time.monotonic() + 15
    published = "0"
    while time.monotonic() < deadline:
        published = _psql_metering(
            "SELECT count(*) FROM outbox "
            f"WHERE event_type = '{event_type}' "
            f"AND payload->>'meter_id' = '{meter_id}' "
            "AND published_at IS NOT NULL"
        )
        if published != "0":
            return
        time.sleep(0.3)
    raise AssertionError(f"{event_type} for {meter_id} was not published")


def test_meters_without_token_are_401(gateway: httpx.Client) -> None:
    apartment_id = str(uuid.uuid4())
    listed = gateway.get(f"/v1/apartments/{apartment_id}/meters")
    created = gateway.post(
        f"/v1/apartments/{apartment_id}/meters",
        json={"kind": "electricity"},
        headers={"Idempotency-Key": str(uuid.uuid4())},
    )
    photo = gateway.get(f"/v1/objects/{uuid.uuid4()}")

    assert listed.status_code == 401
    assert created.status_code == 401
    assert photo.status_code == 401
    assert listed.json()["error"]["code"] == "unauthorized"
    assert listed.headers[REQUEST_ID]


def test_five_meters_are_visible_to_the_other_side(gateway: httpx.Client) -> None:
    owner = _session_client(gateway)
    tenant = _session_client(gateway)
    try:
        created = _create(owner, "landlord")
        apartment_id = str(created["id"])
        invited = _invite(owner, apartment_id, "counterparty")
        assert invited.status_code == 201, invited.text
        accepted = _accept(tenant, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text

        bodies = [
            {"kind": "electricity"},
            {"kind": "cold_water"},
            {"kind": "hot_water"},
            {"kind": "gas"},
            {"kind": "custom", "name": "отопление"},
        ]
        ids: list[str] = []
        for body in bodies:
            added = _add_meter(owner, apartment_id, body)
            assert added.status_code == 201, added.text
            ids.append(str(added.json()["id"]))
            _wait_published("meter.registered", str(added.json()["id"]))

        landlord = owner.get(f"/v1/apartments/{apartment_id}/meters")
        other = tenant.get(f"/v1/apartments/{apartment_id}/meters")
        assert landlord.status_code == 200, landlord.text
        assert other.status_code == 200, other.text
        assert {row["id"] for row in landlord.json()["meters"]} == set(ids)
        assert {row["id"] for row in other.json()["meters"]} == set(ids)
        names = {row.get("name") for row in other.json()["meters"]}
        kinds = {row["kind"] for row in other.json()["meters"]}
        assert kinds == {"electricity", "cold_water", "hot_water", "gas", "custom"}
        assert "отопление" in names
    finally:
        owner.close()
        tenant.close()


def test_tenant_reading_with_photo_matches_for_landlord(gateway: httpx.Client) -> None:
    owner = _session_client(gateway)
    tenant = _session_client(gateway)
    stranger = _session_client(gateway)
    try:
        created = _create(owner, "landlord")
        apartment_id = str(created["id"])
        invited = _invite(owner, apartment_id, "counterparty")
        assert invited.status_code == 201, invited.text
        accepted = _accept(tenant, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text

        meter = _add_meter(owner, apartment_id, {"kind": "electricity"})
        assert meter.status_code == 201, meter.text
        meter_id = str(meter.json()["id"])

        denied = _put_reading(
            owner,
            apartment_id,
            meter_id,
            {"value": 10, "read_on": "2026-12-01"},
        )
        assert denied.status_code == 403
        assert denied.json()["error"]["code"] == "cannot_submit"

        first = _put_reading(
            tenant,
            apartment_id,
            meter_id,
            {
                "value": 12.5,
                "read_on": "2026-12-02",
                "photo": {"content_type": "image/jpeg", "byte_size": len(JPEG)},
            },
        )
        assert first.status_code == 200, first.text
        awaiting = first.json()["reading"]
        assert awaiting["status"] == "awaiting_upload"
        object_id = str(awaiting["photo_object_id"])
        pending = tenant.get(f"/v1/apartments/{apartment_id}/meters/{meter_id}/readings/{MONTH}")
        assert pending.status_code == 404

        _put_bytes(first.json()["upload"], JPEG)
        done = _complete(tenant, object_id)
        assert done.status_code == 200, done.text
        assert done.json()["status"] == "committed"

        seen = _wait_reading(owner, apartment_id, meter_id, value=12.5, photo_object_id=object_id)
        assert seen["read_on"] == "2026-12-02"
        photo = owner.get(f"/v1/objects/{object_id}")
        assert photo.status_code == 200, photo.text
        assert photo.headers["content-type"].startswith("image/jpeg")
        assert photo.content == JPEG
        tenant_photo = tenant.get(f"/v1/objects/{object_id}")
        assert tenant_photo.status_code == 200
        assert tenant_photo.content == JPEG

        listed = owner.get(f"/v1/apartments/{apartment_id}/meters/{meter_id}/readings")
        assert listed.status_code == 200, listed.text
        assert len(listed.json()["readings"]) == 1

        second = _put_reading(
            tenant,
            apartment_id,
            meter_id,
            {"value": 13, "read_on": "2026-12-03"},
        )
        assert second.status_code == 200, second.text
        assert second.json()["reading"]["status"] == "committed"
        replaced = owner.get(f"/v1/apartments/{apartment_id}/meters/{meter_id}/readings/{MONTH}")
        assert replaced.status_code == 200, replaced.text
        assert replaced.json()["value"] == 13
        listed = owner.get(f"/v1/apartments/{apartment_id}/meters/{meter_id}/readings")
        assert len(listed.json()["readings"]) == 1
        _wait_published("reading.committed", meter_id)

        hidden = stranger.get(f"/v1/apartments/{apartment_id}/meters")
        assert hidden.status_code == 403
        assert hidden.json()["error"]["code"] == "not_a_member"
        stolen = stranger.get(f"/v1/objects/{object_id}")
        assert stolen.status_code == 403
        assert stolen.json()["error"]["code"] == "not_a_member"
    finally:
        owner.close()
        tenant.close()
        stranger.close()


def test_pdf_photo_keeps_previous_month_row(gateway: httpx.Client) -> None:
    resident = _session_client(gateway)
    try:
        created = _create(resident, "resident")
        apartment_id = str(created["id"])
        meter = _add_meter(resident, apartment_id, {"kind": "gas"})
        assert meter.status_code == 201, meter.text
        meter_id = str(meter.json()["id"])

        saved = _put_reading(
            resident,
            apartment_id,
            meter_id,
            {"value": 7, "read_on": "2026-12-04"},
        )
        assert saved.status_code == 200, saved.text
        assert saved.json()["reading"]["status"] == "committed"

        declared = _put_reading(
            resident,
            apartment_id,
            meter_id,
            {
                "value": 8,
                "read_on": "2026-12-05",
                "photo": {"content_type": "application/pdf", "byte_size": len(PDF)},
            },
        )
        assert declared.status_code == 400
        assert declared.json()["error"]["code"] == "bad_request"

        oversized = _put_reading(
            resident,
            apartment_id,
            meter_id,
            {
                "value": 8,
                "read_on": "2026-12-05",
                "photo": {"content_type": "image/jpeg", "byte_size": 20_971_521},
            },
        )
        assert oversized.status_code == 400
        assert oversized.json()["error"]["code"] == "bad_request"

        sneaky = _put_reading(
            resident,
            apartment_id,
            meter_id,
            {
                "value": 8,
                "read_on": "2026-12-05",
                "photo": {"content_type": "image/jpeg", "byte_size": len(PDF)},
            },
        )
        assert sneaky.status_code == 200, sneaky.text
        object_id = str(sneaky.json()["reading"]["photo_object_id"])
        _put_bytes(sneaky.json()["upload"], PDF)
        rejected = _complete(resident, object_id)
        assert rejected.status_code == 200, rejected.text
        assert rejected.json()["status"] == "rejected"
        assert "JPEG or PNG" in rejected.json()["reject_reason"]

        stayed = resident.get(f"/v1/apartments/{apartment_id}/meters/{meter_id}/readings/{MONTH}")
        assert stayed.status_code == 200, stayed.text
        assert stayed.json()["value"] == 7
        missing = resident.get(f"/v1/objects/{object_id}")
        assert missing.status_code == 404
    finally:
        resident.close()


def test_dropped_photo_upload_is_not_a_saved_reading(gateway: httpx.Client) -> None:
    resident = _session_client(gateway)
    try:
        created = _create(resident, "resident")
        apartment_id = str(created["id"])
        meter = _add_meter(resident, apartment_id, {"kind": "cold_water"})
        assert meter.status_code == 201, meter.text
        meter_id = str(meter.json()["id"])

        started = _put_reading(
            resident,
            apartment_id,
            meter_id,
            {
                "value": 4,
                "read_on": "2026-12-06",
                "photo": {"content_type": "image/jpeg", "byte_size": len(JPEG)},
            },
        )
        assert started.status_code == 200, started.text
        assert started.json()["reading"]["status"] == "awaiting_upload"
        _put_bytes(started.json()["upload"], JPEG)

        missing = resident.get(f"/v1/apartments/{apartment_id}/meters/{meter_id}/readings/{MONTH}")
        assert missing.status_code == 404
        listed = resident.get(f"/v1/apartments/{apartment_id}/meters/{meter_id}/readings")
        assert listed.status_code == 200, listed.text
        assert listed.json()["readings"] == []
    finally:
        resident.close()


def test_departed_tenant_loses_meters_and_photo(gateway: httpx.Client) -> None:
    owner = _session_client(gateway)
    tenant = _session_client(gateway)
    try:
        created = _create(owner, "landlord")
        apartment_id = str(created["id"])
        meter = _add_meter(owner, apartment_id, {"kind": "hot_water"})
        assert meter.status_code == 201, meter.text
        meter_id = str(meter.json()["id"])
        landlord_only = _put_reading(
            owner,
            apartment_id,
            meter_id,
            {"value": 1, "read_on": "2026-12-07"},
        )
        assert landlord_only.status_code == 403, landlord_only.text
        assert landlord_only.json()["error"]["code"] == "cannot_submit"

        invited = _invite(owner, apartment_id, "counterparty")
        assert invited.status_code == 201, invited.text
        accepted = _accept(tenant, str(invited.json()["code"]))
        assert accepted.status_code == 200, accepted.text

        submitted = _put_reading(
            tenant,
            apartment_id,
            meter_id,
            {
                "value": 21,
                "read_on": "2026-12-07",
                "photo": {"content_type": "image/jpeg", "byte_size": len(JPEG)},
            },
        )
        assert submitted.status_code == 200, submitted.text
        object_id = str(submitted.json()["reading"]["photo_object_id"])
        _put_bytes(submitted.json()["upload"], JPEG)
        done = _complete(tenant, object_id)
        assert done.status_code == 200, done.text
        _wait_reading(owner, apartment_id, meter_id, value=21, photo_object_id=object_id)

        closed = owner.post(
            f"/v1/apartments/{apartment_id}/tenant-side/closure",
            headers={"Idempotency-Key": str(uuid.uuid4())},
        )
        assert closed.status_code == 204, closed.text

        denied = tenant.get(f"/v1/apartments/{apartment_id}/meters")
        assert denied.status_code == 403
        assert denied.json()["error"]["code"] == "not_a_member"
        photo = tenant.get(f"/v1/objects/{object_id}")
        assert photo.status_code == 403
        assert photo.json()["error"]["code"] == "not_a_member"

        kept = owner.get(f"/v1/apartments/{apartment_id}/meters")
        assert kept.status_code == 200, kept.text
        assert len(kept.json()["meters"]) == 1
        reading = owner.get(f"/v1/apartments/{apartment_id}/meters/{meter_id}/readings/{MONTH}")
        assert reading.status_code == 200, reading.text
        assert reading.json()["value"] == 21
        opened = owner.get(f"/v1/objects/{object_id}")
        assert opened.status_code == 200
        assert opened.content == JPEG

        landlord_submit = _put_reading(
            owner,
            apartment_id,
            meter_id,
            {"value": 22, "read_on": "2026-12-08"},
        )
        assert landlord_submit.status_code == 403, landlord_submit.text
        assert landlord_submit.json()["error"]["code"] == "cannot_submit"
        stayed = owner.get(f"/v1/apartments/{apartment_id}/meters/{meter_id}/readings/{MONTH}")
        assert stayed.status_code == 200, stayed.text
        assert stayed.json()["value"] == 21
    finally:
        owner.close()
        tenant.close()


def test_committed_photo_survives_presigned_overwrite(gateway: httpx.Client) -> None:
    resident = _session_client(gateway)
    try:
        created = _create(resident, "resident")
        apartment_id = str(created["id"])
        meter = _add_meter(resident, apartment_id, {"kind": "electricity"})
        assert meter.status_code == 201, meter.text
        meter_id = str(meter.json()["id"])

        started = _put_reading(
            resident,
            apartment_id,
            meter_id,
            {
                "value": 9,
                "read_on": "2026-12-09",
                "photo": {"content_type": "image/jpeg", "byte_size": len(JPEG)},
            },
        )
        assert started.status_code == 200, started.text
        upload = started.json()["upload"]
        object_id = str(started.json()["reading"]["photo_object_id"])
        _put_bytes(upload, JPEG)
        done = _complete(resident, object_id)
        assert done.status_code == 200, done.text
        assert done.json()["status"] == "committed"
        _wait_reading(resident, apartment_id, meter_id, value=9, photo_object_id=object_id)

        headers = {
            str(k): str(v)
            for k, v in dict(upload.get("headers") or {}).items()
            if str(k).lower() != "content-length"
        }
        overwrite = httpx.put(str(upload["url"]), content=OVERWRITE, headers=headers, timeout=10)
        assert overwrite.status_code in {200, 400, 403}

        photo = resident.get(f"/v1/objects/{object_id}")
        assert photo.status_code == 200, photo.text
        assert photo.headers["content-type"].startswith("image/jpeg")
        assert photo.content == JPEG
        assert hashlib.sha256(photo.content).hexdigest() == hashlib.sha256(JPEG).hexdigest()

        again = _complete(resident, object_id)
        assert again.status_code == 200, again.text
        assert again.json()["status"] == "committed"
        photo = resident.get(f"/v1/objects/{object_id}")
        assert photo.content == JPEG
    finally:
        resident.close()


def test_png_photo_and_complete_without_put(gateway: httpx.Client) -> None:
    resident = _session_client(gateway)
    try:
        created = _create(resident, "resident")
        apartment_id = str(created["id"])
        meter = _add_meter(resident, apartment_id, {"kind": "gas"})
        assert meter.status_code == 201, meter.text
        meter_id = str(meter.json()["id"])

        empty = _put_reading(
            resident,
            apartment_id,
            meter_id,
            {
                "value": 1,
                "read_on": "2026-12-10",
                "photo": {"content_type": "image/png", "byte_size": len(PNG)},
            },
        )
        assert empty.status_code == 200, empty.text
        empty_id = str(empty.json()["reading"]["photo_object_id"])
        rejected = _complete(resident, empty_id)
        assert rejected.status_code == 200, rejected.text
        assert rejected.json()["status"] == "rejected"
        missing = resident.get(f"/v1/apartments/{apartment_id}/meters/{meter_id}/readings/{MONTH}")
        assert missing.status_code == 404

        started = _put_reading(
            resident,
            apartment_id,
            meter_id,
            {
                "value": 3,
                "read_on": "2026-12-11",
                "photo": {"content_type": "image/png", "byte_size": len(PNG)},
            },
        )
        assert started.status_code == 200, started.text
        object_id = str(started.json()["reading"]["photo_object_id"])
        _put_bytes(started.json()["upload"], PNG)
        done = _complete(resident, object_id)
        assert done.status_code == 200, done.text
        assert done.json()["status"] == "committed"
        _wait_reading(resident, apartment_id, meter_id, value=3, photo_object_id=object_id)
        photo = resident.get(f"/v1/objects/{object_id}")
        assert photo.status_code == 200, photo.text
        assert photo.headers["content-type"].startswith("image/png")
        assert photo.content == PNG
    finally:
        resident.close()
