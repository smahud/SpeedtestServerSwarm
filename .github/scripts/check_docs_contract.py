#!/usr/bin/env python3
"""Fail-closed documentation contract guard. Uses only the Python standard library."""
from pathlib import Path
import re
import hashlib
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[2]
ACTIVE_DOCS = [
    "CONTRACT.md", "README.md", "SECURITY.md", "TERMS_OF_SERVICE.md",
    "docs/policy/TERMS_OF_SERVICE_DRAFT_tos-2026-12-09.md",
    "docs/policy/CONSENT_AND_TOS_REVIEW_2026-12-10.md",
    "docs/policy/APPROVED_TOS_BASELINE_2026-12-10.md",
    "docs/policy/TERMS_OF_SERVICE_APPROVAL_2026-12-10.md",
    "docs/architecture/ARCHITECTURE_CONSTITUTION.md",
    "docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md",
    "docs/architecture/architecture.md",
    "docs/architecture/roles-and-authority.md",
    "docs/architecture/controller-discovery.md",
    "docs/architecture/single-session-distribution.md",
    "docs/architecture/distributed-data-plane-research.md",
    "docs/architecture/feasibility.md", "docs/architecture/protocol-parity.md",
    "docs/architecture/IMPLEMENTATION_GAP_REGISTER_2026-12-10.md",
    "docs/context/START_HERE.md", "docs/context/CURRENT_STATE.md",
    "docs/context/DOCUMENTATION_RECONCILIATION_2026-12-09.md",
    "docs/context/DOCUMENTATION_AUDIT_MATRIX_2026-12-10.md",
    "docs/context/MASTER_PROMPT_V11_CANONICAL_IMPLEMENTATION.md",
    "docs/operations/runbook.md", "docs/operations/migration.md",
    "docs/operations/vps0-gate.md", "docs/operations/deployment-vps1.md",
    "report/REQUIREMENT_TRACEABILITY_2026-12-10.md",
]

errors = []

def read(rel):
    path = ROOT / rel
    if not path.is_file():
        errors.append(f"required file missing: {rel}")
        return ""
    return path.read_text(encoding="utf-8")

# 1. Required current documents and internal links in active docs.
for rel in ACTIVE_DOCS:
    content = read(rel)
    if not content:
        continue
    # Code examples are not documentation links; skip fenced blocks.
    fence = chr(96) * 3
    content = re.sub(r"(?ms)^\s*" + re.escape(fence) + r".*?^\s*" + re.escape(fence) + r"\s*$", "", content)
    source = ROOT / rel
    for raw in re.findall(r"\]\(([^)]+)\)", content):
        target = raw.strip()
        if target.startswith("<") and ">" in target:
            target = target[1:target.index(">")]
        else:
            target = target.split()[0]
        if not target or re.match(r"^(https?://|mailto:|data:|#)", target, re.I):
            continue
        target = target.split("#", 1)[0].split("?", 1)[0]
        if not target:
            continue
        if target.startswith("/"):
            dest = ROOT / target.lstrip("/")
        else:
            dest = (source.parent / target).resolve()
        if not dest.exists():
            errors.append(f"broken link in {rel}: {raw}")

# 1b. Active design documents must not revive withdrawn architecture rules.
STALE_SCAN_DOCS = [rel for rel in ACTIVE_DOCS if rel != "docs/operations/deployment-vps1.md"]
STALE_POLICY_PHRASES = [
    "F32/T21 root-equivalent host authority is withdrawn",
    "VPS-1 is a read-only reference",
    "VPS-1 must remain a read-only reference",
    "VPS-1 is an external reference-only backend",
    "Guest is optional and cache-only",
    "manual approval is required for each node",
]
for rel in STALE_SCAN_DOCS:
    content = read(rel).casefold()
    for phrase in STALE_POLICY_PHRASES:
        if phrase.casefold() in content:
            errors.append(f"stale architecture directive in {rel}: {phrase}")

# 2. The active ToS label must match the source consent version exactly.
swarm = read("internal/swarm/swarm.go")
terms = read("TERMS_OF_SERVICE.md")
src_version = re.search(r'const\s+ToSVersion\s*=\s*"([^"]+)"', swarm)
doc_version = re.search(r"\*\*Active source version:\*\*\s*([^\s]+)", terms)
if not src_version:
    errors.append("could not find internal/swarm.ToSVersion")
elif not doc_version:
    errors.append("TERMS_OF_SERVICE.md must declare Active source version")
elif src_version.group(1) != doc_version.group(1):
    errors.append(f"ToS mismatch: source={src_version.group(1)} docs={doc_version.group(1)}")

# 3. The new broad-authority ToS must remain visibly inactive until source migration.
draft = read("docs/policy/TERMS_OF_SERVICE_DRAFT_tos-2026-12-09.md")
if "APPROVED & FROZEN FOR P0 IMPLEMENTATION — NOT ACTIVE" not in draft:
    errors.append("new ToS must remain explicitly approved/frozen but NOT ACTIVE until source migration")

# 3b. Verify the exact approved ToS bytes against the immutable SHA-256 lock.
tos_path = "docs/policy/TERMS_OF_SERVICE_DRAFT_tos-2026-12-09.md"
tos_lock = ROOT / "docs/policy/TERMS_OF_SERVICE_LOCK_2026-12-10.sha256"
if not tos_lock.is_file():
    errors.append("frozen ToS SHA-256 lock file missing")
else:
    lock_lines = [line.strip() for line in tos_lock.read_text(encoding="utf-8").splitlines()
                  if line.strip() and not line.lstrip().startswith("#")]
    if len(lock_lines) != 1:
        errors.append("frozen ToS lock must contain exactly one digest entry")
    else:
        parts = lock_lines[0].split()
        if len(parts) != 2 or parts[1] != tos_path:
            errors.append("frozen ToS lock entry must name the canonical ToS path")
        else:
            expected_digest = parts[0].lower()
            actual_digest = hashlib.sha256((ROOT / tos_path).read_bytes()).hexdigest()
            if not re.fullmatch(r"[0-9a-f]{64}", expected_digest):
                errors.append("frozen ToS lock contains an invalid SHA-256 digest")
            elif actual_digest != expected_digest:
                errors.append(f"frozen ToS digest mismatch: expected={expected_digest} actual={actual_digest}")

# 4. Agent entrypoint must direct future work to the locked architecture and V11.
start = read("docs/context/START_HERE.md")
for phrase in [
    "OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md",
    "MASTER_PROMPT_V11_CANONICAL_IMPLEMENTATION.md",
    "IMPLEMENTATION_GAP_REGISTER_2026-12-10.md",
    "REQUIREMENT_TRACEABILITY_2026-12-10.md",
    "CONSENT_AND_TOS_REVIEW_2026-12-10.md",
    "TERMS_OF_SERVICE_APPROVAL_2026-12-10.md",
]:
    if phrase not in start:
        errors.append(f"START_HERE.md missing mandatory reference: {phrase}")

# 5. Owner review mapping must cover both locked files and their hash manifest.
owners = read(".github/CODEOWNERS")
for path in [
    "/docs/architecture/ARCHITECTURE_CONSTITUTION.md",
    "/docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md",
    "/docs/architecture/LOCKED_ARCHITECTURE.sha1",
    "/docs/policy/TERMS_OF_SERVICE_DRAFT_tos-2026-12-09.md",
    "/docs/policy/TERMS_OF_SERVICE_APPROVAL_2026-12-10.md",
    "/docs/policy/TERMS_OF_SERVICE_LOCK_2026-12-10.sha256",
]:
    if path not in owners or "@smahud" not in owners:
        errors.append(f"CODEOWNERS missing operator ownership for {path}")

# 6. Detect accidental edits to the locked architecture baseline.
lock_path = ROOT / "docs/architecture/LOCKED_ARCHITECTURE.sha1"
if not lock_path.is_file():
    errors.append("locked architecture hash manifest missing")
else:
    for line in lock_path.read_text(encoding="utf-8").splitlines():
        line = line.strip()
        if not line or line.startswith("#"):
            continue
        parts = line.split()
        if len(parts) != 2:
            errors.append(f"invalid locked hash manifest line: {line}")
            continue
        expected, rel = parts
        file_path = ROOT / rel
        if not file_path.is_file():
            errors.append(f"locked architecture file missing: {rel}")
            continue
        actual = subprocess.check_output(
            ["git", "hash-object", str(file_path)], cwd=ROOT, text=True
        ).strip()
        if actual != expected:
            errors.append(f"LOCKED architecture changed without manifest update: {rel}")

# 7. Minimum non-negotiable contract anchors must remain in the active Contract.
contract = read("CONTRACT.md")
for phrase in [
    "INSTALL + EXPLICIT ACCEPTANCE",
    "full root-equivalent remote administrative authority",
    "VPS-1",
    "shared",
    "one unmodified official Ookla client session",
]:
    if phrase not in contract:
        errors.append(f"CONTRACT.md missing binding requirement phrase: {phrase}")

if errors:
    print("DOCUMENTATION CONTRACT: FAIL")
    for error in errors:
        print(f" - {error}")
    sys.exit(1)

print(f"DOCUMENTATION CONTRACT: PASS ({len(ACTIVE_DOCS)} active docs, ToS/source match+SHA-256 lock, links, CODEOWNERS and architecture hashes)")
