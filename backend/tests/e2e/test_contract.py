"""Property-based checks that implemented operations match api/openapi.yaml.

Each service that implements a tag adds it to IMPLEMENTED. Operations of
other tags are only sketches and would fail every check.
"""

from pathlib import Path

import pytest
import schemathesis
import yaml

from conftest import base_url

SPEC = Path(__file__).resolve().parents[2] / "api" / "openapi.yaml"
IMPLEMENTED = {"content": "api-gateway"}


def domain_contract() -> dict:
    # JWT is checked on api-gateway in a later step. Until then the loaded
    # contract drops the security requirement so schemathesis does not
    # demand a bearer token.
    raw = yaml.safe_load(SPEC.read_text(encoding="utf-8"))
    raw.pop("security", None)
    for item in raw["paths"].values():
        for op in item.values():
            if isinstance(op, dict):
                op.pop("security", None)
    return raw


schema = schemathesis.openapi.from_dict(domain_contract()).include(tag=list(IMPLEMENTED))


@pytest.mark.contract
@schema.parametrize()
def test_operation_matches_contract(case: schemathesis.Case) -> None:
    (tag,) = case.operation.tags
    case.call_and_validate(base_url=base_url(IMPLEMENTED[tag]))
