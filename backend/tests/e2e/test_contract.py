"""Property-based checks that implemented operations match api/openapi.yaml.

A tag may be only partly live, so the schema is filtered to operationIds
that already answer instead of 501.
"""

import uuid
from pathlib import Path
from zoneinfo import ZoneInfo, ZoneInfoNotFoundError

import pytest
import schemathesis
import yaml

from conftest import base_url

SPEC = Path(__file__).resolve().parents[2] / "api" / "openapi.yaml"
IMPLEMENTED = [
    "requestSignInCode",
    "createSession",
    "refreshSession",
    "deleteCurrentSession",
    "putDevice",
    "listStories",
    "getStory",
    "listApartments",
    "createApartment",
    "getApartment",
    "createInvite",
    "getInvite",
    "acceptInvite",
    "transferOwnership",
    "removeMember",
    "closeTenantSide",
    "createRoom",
    "updateRoom",
    "createAppliance",
    "updateAppliance",
    "replaceAppliance",
    "getEntitlement",
    "submitPurchase",
    "receiveAppStoreNotification",
    "receiveGooglePlayNotification",
    "listMeters",
    "createMeter",
    "listReadings",
    "getReading",
    "putReading",
    "getObject",
    "completeObject",
    "listTasks",
    "createMaintenanceTask",
    "completeMaintenanceTask",
    "getPayment",
    "attachPaymentReceipt",
    "submitPayment",
    "confirmPayment",
    "listDocuments",
    "createDocument",
    "deleteDocument",
    "listHistory",
    "getNotificationPreferences",
    "updateNotificationPreferences",
    "listLandlordApartments",
]


schema = schemathesis.openapi.from_dict(yaml.safe_load(SPEC.read_text(encoding="utf-8"))).include(
    operation_id=IMPLEMENTED
)


@pytest.mark.contract
@schema.parametrize()
def test_operation_matches_contract(case: schemathesis.Case, access_token: str) -> None:
    # Schemathesis reuses generated Idempotency-Key values across examples.
    # A fresh key keeps 422 from masking the contract status of this call.
    if case.headers and "Idempotency-Key" in case.headers:
        case.headers["Idempotency-Key"] = str(uuid.uuid4())
    # time.LoadLocation rejects names the timezone pattern still allows.
    if isinstance(case.body, dict) and isinstance(case.body.get("timezone"), str):
        try:
            ZoneInfo(case.body["timezone"])
        except (ZoneInfoNotFoundError, ValueError):
            case.body["timezone"] = "UTC"
    case.call_and_validate(
        base_url=base_url("api-gateway"),
        headers={"Authorization": f"Bearer {access_token}"},
    )
