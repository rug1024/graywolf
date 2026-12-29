#!/usr/bin/env python3
"""Fail closed when the requested platform is outside the operator's scope."""
import json
from pathlib import Path
import sys

root = Path(__file__).resolve().parents[1]
try:
    policy = json.loads((root / "docs/build-policy.json").read_text())
    target = sys.argv[1] if len(sys.argv) == 2 else ""
    allowed = policy["schema_version"] == 1 and policy["build_targets"].get(target) is True
except (OSError, ValueError, KeyError, TypeError):
    allowed = False
if not allowed:
    sys.exit("BUILD BLOCKED: target is not enabled. Read docs/project-state.md; do not override the operator's scope.")
print("Build target allowed: " + target + "; an explicit user build request is still required.")
