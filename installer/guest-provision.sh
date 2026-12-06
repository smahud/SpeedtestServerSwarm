#!/usr/bin/env bash
# ============================================================================
# SpeedtestServerSwarm — OPTIONAL Guest Discovery provisioning (V7b F31/T20
# §5.2). Run ON THE PROVISIONING NODE by its operator, EXPLICITLY enabled,
# with the operator's OWN appropriately scoped Cloudflare credentials kept
# LOCAL (never sent to the Controller, another node, the Worker, Git or any
# report).
#
#   installer/guest-provision.sh --work /opt/speedtestserver-node
#
# Workflow (CONTRACT §0.3 / F31):
#   1. operator explicitly runs this script (explicit enablement);
#   2. credentials are read from LOCAL environment variables:
#        CLOUDFLARE_API_TOKEN  (or CF_API_TOKEN)  — Workers + KV scoped
#        CLOUDFLARE_ACCOUNT_ID (or CF_ACCOUNT_ID) — optional (auto-resolved)
#   3. creates/configures the Workers KV namespace;
#   4. deploys the repository's existing Guest Worker code (guest/src);
#   5. pins the CONTROLLER PUBLIC trust key (from the workspace .env
#      STS_TRUST_PUB or --trust-pub) — NEVER a private key;
#   6. sets the initial controller origin (STS_MASTER_API or --origin);
#   7. verifies worker health (/healthz) and discovery readiness;
#   8. prints the EXACT controller approval command (the operator submits
#      the Worker URL for authenticated/auditable approval via
#      POST /swarm/v1/admin/guests — which persists the list and force
#      re-announces it to every node).
#
# Requires: bash, curl, node+npx (wrangler). No paid Cloudflare service.
# Credentials NEVER leave this host except to api.cloudflare.com over TLS.
# Fail-closed everywhere. --dry-run prints the plan without touching CF.
set -u
set -o pipefail

WORK=""
TRUST_PUB=""
ORIGIN=""
WORKER_NAME="speedtestserver-guest"
DRY_RUN=0
CONTROLLER_URL=""
CONTROL_TOKEN=""

usage() {
  cat <<'EOF'
usage: installer/guest-provision.sh --work <node-workspace> [options]

options:
  --work DIR        node workspace (default /opt/speedtestserver-node);
                    STS_TRUST_PUB + STS_MASTER_API are read from DIR/.env
  --trust-pub HEX   controller signer public key (64 hex chars) override
  --origin URL      controller origin override (https://host:8080)
  --name NAME       worker name (default speedtestserver-guest)
  --controller URL  controller API URL for the approval submission printout
  --dry-run         print the plan; contact nothing
  -h | --help

environment (LOCAL ONLY, never transmitted except to api.cloudflare.com):
  CLOUDFLARE_API_TOKEN / CF_API_TOKEN      (required, Workers+KV scoped)
  CLOUDFLARE_ACCOUNT_ID / CF_ACCOUNT_ID    (optional, auto-resolved)
EOF
}

while [ $# -gt 0 ]; do
  case "$1" in
    --work) WORK="${2:-}"; shift 2 ;;
    --trust-pub) TRUST_PUB="${2:-}"; shift 2 ;;
    --origin) ORIGIN="${2:-}"; shift 2 ;;
    --name) WORKER_NAME="${2:-}"; shift 2 ;;
    --controller) CONTROLLER_URL="${2:-}"; shift 2 ;;
    --dry-run) DRY_RUN=1; shift ;;
    -h|--help) usage; exit 0 ;;
    *) echo "guest-provision: unknown option $1" >&2; usage >&2; exit 2 ;;
  esac
done

[ -n "$WORK" ] || WORK="/opt/speedtestserver-node"
ENV_FILE="$WORK/.env"

# ---- read the node workspace .env as DATA (parsed, never sourced) --------
read_env() {
  [ -r "$ENV_FILE" ] || return 0
  awk -F= -v key="$1" '
    /^[A-Za-z_][A-Za-z0-9_]*=/ {
      k=$1; sub(/^[ \t]+|[ \t]+$/, "", k);
      if (k == key) { $1=""; sub(/^=/, ""); sub(/^[ \t]+|[ \t]+$/, ""); print; exit }
    }' "$ENV_FILE"
}

if [ -z "$TRUST_PUB" ]; then
  TRUST_PUB="$(read_env STS_TRUST_PUB)"
fi
if [ -z "$ORIGIN" ]; then
  ORIGIN="$(read_env STS_MASTER_API)"
fi
if [ -z "$CONTROLLER_URL" ]; then
  CONTROLLER_URL="$ORIGIN"
fi
CONTROL_TOKEN="$(read_env STS_CONTROL_TOKEN)"

fail() { echo "guest-provision: $*" >&2; exit 1; }

# ---- fail-closed validation -----------------------------------------------
[ "$DRY_RUN" -eq 1 ] || {
  TOKEN="${CLOUDFLARE_API_TOKEN:-${CF_API_TOKEN:-}}"
  [ -n "$TOKEN" ] || fail "no Cloudflare API token in the local environment (CLOUDFLARE_API_TOKEN/CF_API_TOKEN); refusing to run"
  command -v npx >/dev/null 2>&1 || fail "npx (Node.js) is required locally for wrangler; refusing to run"
}
[ -n "$TRUST_PUB" ] || fail "controller public trust key missing: set STS_TRUST_PUB in $ENV_FILE or pass --trust-pub (PUBLIC key only — a private key is never accepted here)"
echo "$TRUST_PUB" | grep -Eq '^[0-9a-fA-F]{64}$' || fail "STS_TRUST_PUB must be 64 hex characters (the controller signer PUBLIC key)"
[ -n "$ORIGIN" ] || fail "controller origin missing: set STS_MASTER_API in $ENV_FILE or pass --origin"
case "$ORIGIN" in
  https://*|http://*) ;;
  *) fail "origin must be an absolute http(s):// URL" ;;
esac

# ---- the plan ----------------------------------------------------------------
HERE="$(cd "$(dirname "$0")/.." && pwd)"
GUEST_SRC="$HERE/guest"
[ -d "$GUEST_SRC/src" ] || fail "guest worker source not found at $GUEST_SRC (run from the repository)"

cat <<EOF
guest-provision plan (F31/T20 §5.2):
  workspace      $WORK
  worker name    $WORKER_NAME
  worker source  $GUEST_SRC/src/worker.ts (repository code, unmodified)
  KV namespace   ${WORKER_NAME} (binding SWARM_KV, persistent last-known-good)
  TRUST_PUB      $TRUST_PUB (controller PUBLIC key pinned; fail-closed worker)
  SWARM_ORIGIN   $ORIGIN (bootstrap/fallback origin; the worker follows the
                 newest VERIFIED controller locator announced in signed docs)
  worker URL     https://$WORKER_NAME.<account-subdomain>.workers.dev
  approval       POST $CONTROLLER_URL/swarm/v1/admin/guests (operator token)
EOF

if [ "$DRY_RUN" -eq 1 ]; then
  echo "dry-run: no Cloudflare resources were created or modified"
  exit 0
fi

# ---- provisioning (wrangler, credentials from the local environment) -------
cd "$GUEST_SRC" || fail "cannot enter $GUEST_SRC"

KV_JSON="$(npx --yes wrangler kv namespace create "$WORKER_NAME" --json 2>&1)" || fail "KV namespace creation failed: $KV_JSON"
KV_ID="$(printf '%s' "$KV_JSON" | sed -n 's/.*"id":"\([0-9a-f]\{32,\}\)".*/\1/p' | head -1)"
[ -n "$KV_ID" ] || fail "could not parse the KV namespace id from: $KV_JSON"
echo "guest-provision: KV namespace $WORKER_NAME id=$KV_ID"

cat > wrangler.provision.toml <<EOF
name = "$WORKER_NAME"
main = "src/worker.ts"
compatibility_date = "2026-11-20"

[vars]
SWARM_ORIGIN = "$ORIGIN"
TRUST_PUB = "$TRUST_PUB"

[[kv_namespaces]]
binding = "SWARM_KV"
id = "$KV_ID"
EOF

DEPLOY_OUT="$(npx --yes wrangler deploy -c wrangler.provision.toml 2>&1)" || fail "worker deploy failed: $DEPLOY_OUT"
echo "$DEPLOY_OUT" | tail -5
GUEST_URL="$(printf '%s' "$DEPLOY_OUT" | sed -n 's#.*\(https://[0-9a-zA-Z.-]*\.workers\.dev\).*#\1#p' | head -1)"
[ -n "$GUEST_URL" ] || fail "could not parse the deployed worker URL from the wrangler output"
rm -f wrangler.provision.toml

# ---- verify worker health ----------------------------------------------------
HEALTH="$(curl -fsS --max-time 20 "$GUEST_URL/healthz" 2>&1)" || fail "worker /healthz unreachable after deploy: $GUEST_URL/healthz"
echo "$HEALTH" | grep -q '"trust_pinned":true' || fail "worker health shows the trust anchor is NOT pinned: $HEALTH"
echo "$HEALTH" | grep -q '"kv_bound":true' || fail "worker health shows KV is NOT bound: $HEALTH"
echo "guest-provision: worker healthy at $GUEST_URL"

# ---- submission printout (the operator approves; the script never holds
# controller credentials unless they are already in this workspace) ----------
cat <<EOF

guest-provision: COMPLETE. Approve the guest on the controller (operator):

  curl -fsS -X POST "$CONTROLLER_URL/swarm/v1/admin/guests" \\
    -H "Authorization: Bearer <STS_CONTROL_TOKEN>" \\
    -H "Content-Type: application/json" \\
    -d '{"approve":["$GUEST_URL"]}'

Approval persists the list durably and force re-announces it: every node
learns $GUEST_URL through the signed snapshot — no .env edits anywhere.
Cloudflare credentials stayed on this host and were NOT transmitted to the
controller, any node or the worker.
EOF
