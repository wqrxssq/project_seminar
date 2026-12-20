"""Property-based checks that implemented operations match api/openapi.yaml.

Each service that implements a tag adds it to IMPLEMENTED. Operations of
other tags are only sketches and would fail every check.
"""

import uuid
from pathlib import Path

import pytest
import schemathesis
import yaml

from conftest import base_url

SPEC = Path(__file__).resolve().parents[2] / "api" / "openapi.yaml"
IMPLEMENTED = {"content": "api-gateway", "auth": "api-gateway"}


schema = schemathesis.openapi.from_dict(yaml.safe_load(SPEC.read_text(encoding="utf-8"))).include(
    tag=list(IMPLEMENTED)
)


@pytest.mark.contract
@schema.parametrize()
def test_operation_matches_contract(case: schemathesis.Case, access_token: str) -> None:
    (tag,) = case.operation.tags
    # Schemathesis reuses generated Idempotency-Key values across examples.
    # A fresh key keeps 422 from masking the contract status of this call.
    if case.headers and "Idempotency-Key" in case.headers:
        case.headers["Idempotency-Key"] = str(uuid.uuid4())
    case.call_and_validate(
        base_url=base_url(IMPLEMENTED[tag]),
        headers={"Authorization": f"Bearer {access_token}"},
    )
