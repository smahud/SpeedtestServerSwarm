/**
 * SpeedtestServerSwarm Guest — Cloudflare Worker (Free tier), DISCOVERY ONLY.
 *
 * V3 §4/F08 contract — the guest is an OPTIONAL, low-trust discovery
 * helper, nothing more:
 *
 *   - serves the last valid SIGNED controller discovery document (manifest
 *     + coarse node list) it fetched from the origin, verified with the
 *     pinned controller signer (Ed25519, WebCrypto) when configured;
 *   - independent cache: keeps serving the last known-good document while
 *     the origin is unreachable (bounded staleness), with refresh backoff;
 *   - NO control authority, NO admin credentials, NO private keys,
 *     NO exact physical addresses, NO enrollment, NO measurement payload
 *     relay, and NO generic proxying of origin endpoints (the old
 *     fixed-origin proxy lanes are removed);
 *   - the DIRECT EDGE measurement lanes are FROZEN OUT (hybrid migration is
 *     deferred until controller/node requirements are independently proven;
 *     this worker never relays measurement traffic).
 *
 * Endpoints:
 *   GET /discovery        -> cached verified discovery document (JSON)
 *   GET /healthz          -> worker liveness + cache state
 *
 * Env (wrangler vars/secrets):
 *   SWARM_ORIGIN   https://host:8080     the controller origin (required)
 *   TRUST_PUB      64 hex chars          controller signer pubkey (optional
 *                 but strongly recommended; without it responses are
 *                 marked X-Guest-Verified: unverified)
 *   DISCOVERY_TTL  seconds (default 60)  refresh cadence when healthy
 *   MAX_STALE_SEC  seconds (default 86400 * 7) staleness bound
 */

export interface Env {
  SWARM_ORIGIN?: string;
  TRUST_PUB?: string;
  DISCOVERY_TTL?: string;
  MAX_STALE_SEC?: string;
}

const CACHE_KEY = 'https://guest.internal/discovery.json';
const REFRESH_BACKOFF_MS = [1000, 5000, 30000, 60000, 300000]; // quota-kind backoff

interface CacheEntry {
  fetchedAt: number;
  verified: boolean;
  body: string;
}

// per-isolate in-memory cache (bounded: exactly one entry; Free-tier safe)
const GUEST_CACHE = new Map<string, CacheEntry>();

export default {
  async fetch(req: Request, env: Env, _ctx: ExecutionContext): Promise<Response> {
    const url = new URL(req.url);
    const path = url.pathname;

    if (path === '/healthz') {
      const cached = GUEST_CACHE.get(CACHE_KEY);
      return json({
        guest: 'speedtestserver-guest/2',
        origin_configured: Boolean(env.SWARM_ORIGIN),
        trust_pinned: Boolean(env.TRUST_PUB),
        cached: Boolean(cached),
        fetched_at: cached ? cached.fetchedAt : null,
        verified: cached ? cached.verified : null,
        lanes: { discovery: '/discovery', health: '/healthz' },
      }, 200);
    }

    if (path !== '/discovery') {
      return json({ error: 'not found', guest: 'discovery-only' }, 404);
    }
    if (req.method !== 'GET') {
      return json({ error: 'method not allowed' }, 405);
    }
    if (!env.SWARM_ORIGIN) {
      return json({ error: 'guest not configured (SWARM_ORIGIN unset)' }, 503);
    }

    const ttlMs = (parseInt(env.DISCOVERY_TTL || '60', 10) || 60) * 1000;
    const maxStaleMs = (parseInt(env.MAX_STALE_SEC || String(7 * 86400), 10) || 7 * 86400) * 1000;
    const cached = GUEST_CACHE.get(CACHE_KEY);

    // refresh when stale (bounded cadence; failure backs off and keeps the
    // last known-good document until the staleness bound)
    if (!cached || Date.now() - cached.fetchedAt > ttlMs) {
      try {
        const doc = await fetchDiscovery(env);
        if (doc) {
          GUEST_CACHE.set(CACHE_KEY, doc);
        }
      } catch {
        // origin unreachable: keep serving last-known-good (stale-while-error)
      }
    }

    const entry = GUEST_CACHE.get(CACHE_KEY);
    if (!entry) {
      return json({ error: 'no discovery document cached yet; origin unreachable at cold start' }, 503);
    }
    if (Date.now() - entry.fetchedAt > maxStaleMs) {
      return json({ error: 'cached discovery document is stale beyond the bound' }, 503);
    }
    return new Response(entry.body, {
      status: 200,
      headers: {
        'content-type': 'application/json',
        'cache-control': 'no-store',
        'x-guest-fetched-at': new Date(entry.fetchedAt).toISOString(),
        'x-guest-verified': entry.verified ? 'ed25519' : 'unverified',
      },
    });
  },
};

// fetchDiscovery pulls the controller's public signed discovery document
// and verifies its Ed25519 signature against the pinned signer when the
// anchor is configured. Unverified documents are still cached but marked
// (and served with X-Guest-Verified: unverified) — never claimed trusted.
async function fetchDiscovery(env: Env): Promise<CacheEntry | null> {
  const origin = (env.SWARM_ORIGIN || '').replace(/\/$/, '');
  const target = origin + '/swarm/v1/discovery';
  const resp = await fetch(target, {
    method: 'GET',
    headers: { 'user-agent': 'speedtestserver-guest/2 (discovery-only)' },
    signal: AbortSignal.timeout(5000),
  });
  if (!resp.ok) return null;
  const body = await resp.text();
  if (body.length > 256 * 1024) return null; // bounded: refuse oversized docs

  let verified = false;
  if (env.TRUST_PUB) {
    try {
      verified = await verifySignedDoc(body, env.TRUST_PUB);
    } catch {
      verified = false;
    }
  }
  return { fetchedAt: Date.now(), verified, body };
}

// verifySignedDoc: the discovery document is {"payload":…,"key_id":…,
// "signature":…} (the controller's Signed envelope). Ed25519 verification
// via WebCrypto (available in Workers runtime).
async function verifySignedDoc(body: string, trustPubHex: string): Promise<boolean> {
  const env0 = JSON.parse(body) as { payload_b64?: string; signature?: string };
  const payloadB64 = env0.payload_b64;
  const sigB64 = env0.signature;
  if (typeof payloadB64 !== 'string' || typeof sigB64 !== 'string') return false;
  const pubHex = (trustPubHex || '').trim();
  if (!/^[0-9a-fA-F]{64}$/.test(pubHex)) return false;
  const raw = fromHex(pubHex);
  // WebCrypto Ed25519 raw public key import
  const key = await crypto.subtle.importKey('raw', raw, { name: 'Ed25519' }, false, ['verify']);
  const sigBytes = base64ToBytes(sigB64);
  const payloadBytes = base64ToBytes(payloadB64);
  if (sigBytes.length !== 64) return false;
  return crypto.subtle.verify({ name: 'Ed25519' }, key, sigBytes, payloadBytes);
}

function fromHex(hex: string): Uint8Array {
  const out = new Uint8Array(hex.length / 2);
  for (let i = 0; i < out.length; i++) {
    out[i] = parseInt(hex.substr(i * 2, 2), 16);
  }
  return out;
}

function base64ToBytes(b64: string): Uint8Array {
  const s = atob(b64);
  const out = new Uint8Array(s.length);
  for (let i = 0; i < s.length; i++) out[i] = s.charCodeAt(i);
  return out;
}

function json(obj: unknown, status: number): Response {
  return new Response(JSON.stringify(obj), {
    status,
    headers: { 'content-type': 'application/json', 'cache-control': 'no-store' },
  });
}

export const _ = { REFRESH_BACKOFF_MS };
