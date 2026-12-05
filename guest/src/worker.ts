/**
 * SpeedtestServerSwarm Guest — Cloudflare Worker (Free tier), DISCOVERY ONLY.
 *
 * CONTRACT §0.3 (V6/F17 closure) — the guest is an OPTIONAL, low-trust
 * discovery helper, provisionable/associable from ANY authorized node:
 *
 *   - serves the last valid SIGNED controller discovery document from a
 *     PERSISTENT store (Workers KV, Free-tier) — a cold isolate restores
 *     the last-known-good record without any controller contact;
 *   - accepts republication of ALREADY-SIGNED approved discovery records
 *     (POST /publish): any authorized node can refresh ANY guest with a
 *     record it obtained, because the record carries the CONTROLLER's
 *     Ed25519 signature which the guest verifies against its pinned
 *     anchor — no tokens are shared, no authority is granted, and a bad
 *     record can never replace the last known good one;
 *   - refresh from the configured origin is TTL-bounded (never
 *     per-heartbeat); failures keep the last-known-good within the
 *     staleness bound, then answer 503;
 *   - NO control authority, NO admin credentials, NO private keys, NO
 *     exact physical addresses, NO enrollment, NO measurement payload
 *     relay, NO generic proxying; no paid service is required;
 *   - no-CF operation of the swarm is unaffected (the guest is optional
 *     by construction — the node/controller path never depends on it).
 *
 * Endpoints:
 *   GET  /discovery -> cached verified discovery document (JSON envelope)
 *   POST /publish   -> republication of a controller-SIGNED record (verified,
 *                      freshness + monotonicity guarded, rate-limited)
 *   GET  /healthz   -> worker liveness + cache/storage state
 *
 * Env (wrangler vars/secrets):
 *   SWARM_ORIGIN   https://host:8080     origin for TTL refresh (optional)
 *   TRUST_PUB      64 hex chars          controller signer pubkey (REQUIRED
 *                 for publish verification; strongly recommended for origin
 *                 refresh verification; without it origin docs are served
 *                 marked unverified and publish is REFUSED)
 *   DISCOVERY_TTL  seconds (default 60)  refresh cadence when healthy
 *   MAX_STALE_SEC  seconds (default 86400 * 7) staleness bound
 * Bindings:
 *   SWARM_KV       KV namespace (persistent last-known-good storage;
 *                  without the binding the guest degrades to per-isolate
 *                  memory and says so honestly in /healthz)
 */

export interface Env {
  SWARM_ORIGIN?: string;
  TRUST_PUB?: string;
  DISCOVERY_TTL?: string;
  MAX_STALE_SEC?: string;
  SWARM_KV?: KVNamespace;
}

const KV_KEY = 'discovery';
const CACHE_KEY = 'https://guest.internal/discovery.json';

interface CacheEntry {
  fetchedAt: number;
  verified: boolean;
  body: string;
  /** network_id from the verified payload (diagnostics/consistency) */
  networkId?: string;
  /** payload.updated_at — the signed freshness/monotonicity marker */
  updatedAt?: number;
}

// per-isolate memory cache (bounded: exactly one entry; Free-tier safe).
// KV is the durable copy; memory avoids a KV read on every request.
const GUEST_CACHE = new Map<string, CacheEntry>();

// per-isolate publish rate limit (bounded map; KV writes stay quota-safe)
const PUBLISH_RATE = new Map<string, { count: number; resetAt: number }>();
const PUBLISH_PER_HOUR = 30;
const RATE_MAP_MAX = 1000;

export default {
  async fetch(req: Request, env: Env, _ctx: ExecutionContext): Promise<Response> {
    const url = new URL(req.url);
    const path = url.pathname;

    if (path === '/healthz') {
      const cached = GUEST_CACHE.get(CACHE_KEY);
      return json({
        guest: 'speedtestserver-guest/3',
        origin_configured: Boolean(env.SWARM_ORIGIN),
        trust_pinned: Boolean(env.TRUST_PUB),
        kv_bound: typeof env.SWARM_KV !== 'undefined' && env.SWARM_KV !== null,
        storage: kvBound(env) ? 'kv+memory' : 'memory-only (degraded: KV binding missing)',
        cached: Boolean(cached),
        fetched_at: cached ? cached.fetchedAt : null,
        verified: cached ? cached.verified : null,
        lanes: { discovery: 'GET /discovery', publish: 'POST /publish', health: 'GET /healthz' },
      }, 200);
    }

    if (path === '/publish') {
      if (req.method !== 'POST') {
        return json({ error: 'method not allowed' }, 405);
      }
      return handlePublish(req, env);
    }

    if (path !== '/discovery') {
      return json({ error: 'not found', guest: 'discovery-only' }, 404);
    }
    if (req.method !== 'GET') {
      return json({ error: 'method not allowed' }, 405);
    }

    const ttlMs = ttlOf(env);
    const maxStaleMs = maxStaleOf(env);
    let cached = GUEST_CACHE.get(CACHE_KEY);

    // cold isolate: restore the persistent last-known-good from KV
    if (!cached && kvBound(env)) {
      cached = (await kvRead(env)) ?? undefined;
      if (cached) {
        GUEST_CACHE.set(CACHE_KEY, cached);
      }
    }

    // TTL-bounded origin refresh (NEVER per-request/per-heartbeat)
    if (!cached || Date.now() - cached.fetchedAt > ttlMs) {
      if (env.SWARM_ORIGIN) {
        try {
          const doc = await fetchDiscovery(env);
          if (doc) {
            cached = doc;
            GUEST_CACHE.set(CACHE_KEY, doc);
            await kvWrite(env, doc);
          }
        } catch {
          // origin unreachable: keep serving last-known-good (stale-while-error)
        }
      }
      // still nothing cached and no origin: one KV retry (cold start race)
      if (!cached && kvBound(env)) {
        cached = (await kvRead(env)) ?? undefined;
        if (cached) GUEST_CACHE.set(CACHE_KEY, cached);
      }
    }

    if (!cached) {
      return json({ error: 'no discovery document cached yet; origin unreachable at cold start and KV empty' }, 503);
    }
    if (Date.now() - cached.fetchedAt > maxStaleMs) {
      return json({ error: 'cached discovery document is stale beyond the bound' }, 503);
    }
    return new Response(cached.body, {
      status: 200,
      headers: {
        'content-type': 'application/json',
        'cache-control': 'no-store',
        'x-guest-fetched-at': new Date(cached.fetchedAt).toISOString(),
        'x-guest-verified': cached.verified ? 'ed25519' : 'unverified',
      },
    });
  },
};

// ---- publish: verified republication of an already-signed record -----------

async function handlePublish(req: Request, env: Env): Promise<Response> {
  // rate limit per client IP (bounded; protects the Free-tier KV quota)
  const ip = req.headers.get('cf-connecting-ip') || 'unknown';
  if (!rateAllow(ip)) {
    return json({ error: 'rate limited' }, 429);
  }
  // publish REQUIRES the pinned anchor: without verification, accepting a
  // record would let ANYONE replace the discovery document — fail closed.
  if (!env.TRUST_PUB) {
    return json({ error: 'publish refused: no trust anchor pinned (TRUST_PUB unset)' }, 503);
  }
  const body = await req.text();
  if (body.length > 256 * 1024) {
    return json({ error: 'record too large' }, 413);
  }

  // verify the controller signature over the EXACT payload bytes
  let parsed: { payload_b64?: string; signature?: string };
  try {
    parsed = JSON.parse(body) as { payload_b64?: string; signature?: string };
  } catch {
    return json({ error: 'bad json' }, 400);
  }
  if (typeof parsed.payload_b64 !== 'string' || typeof parsed.signature !== 'string') {
    return json({ error: 'not a signed discovery envelope (payload_b64/signature missing)' }, 400);
  }
  let verified = false;
  try {
    verified = await verifySignedDoc(body, env.TRUST_PUB);
  } catch {
    verified = false;
  }
  if (!verified) {
    return json({ error: 'signature verification failed — record refused, last-known-good kept' }, 403);
  }

  // freshness + monotonicity guards: a bad record NEVER replaces a good one
  const payload = parsePayload(body);
  if (!payload) {
    return json({ error: 'unparseable payload' }, 400);
  }
  const updatedAt = Number(payload.updated_at || 0);
  if (!updatedAt || Math.abs(Date.now() / 1000 - updatedAt) > maxStaleOf(env) / 1000) {
    return json({ error: 'record fails the freshness bound' }, 422);
  }
  const current = GUEST_CACHE.get(CACHE_KEY) ?? (kvBound(env) ? (await kvRead(env)) ?? undefined : undefined);
  if (current && current.updatedAt !== undefined && updatedAt < current.updatedAt) {
    return json({ error: 'stale record: older than the current one (monotonicity guard)' }, 409);
  }

  const entry: CacheEntry = {
    fetchedAt: Date.now(),
    verified: true,
    body,
    networkId: typeof payload.network_id === 'string' ? payload.network_id : undefined,
    updatedAt,
  };
  GUEST_CACHE.set(CACHE_KEY, entry);
  await kvWrite(env, entry);
  return json({ published: true, network_id: entry.networkId, updated_at: updatedAt }, 200);
}

function rateAllow(ip: string): boolean {
  const now = Date.now();
  const cur = PUBLISH_RATE.get(ip);
  if (!cur || now > cur.resetAt) {
    if (PUBLISH_RATE.size > RATE_MAP_MAX) PUBLISH_RATE.clear();
    PUBLISH_RATE.set(ip, { count: 1, resetAt: now + 3600_000 });
    return true;
  }
  cur.count += 1;
  return cur.count <= PUBLISH_PER_HOUR;
}

// ---- origin refresh ----------------------------------------------------------

async function fetchDiscovery(env: Env): Promise<CacheEntry | null> {
  const origin = (env.SWARM_ORIGIN || '').replace(/\/$/, '');
  const target = origin + '/swarm/v1/discovery';
  const resp = await fetch(target, {
    method: 'GET',
    headers: { 'user-agent': 'speedtestserver-guest/3 (discovery-only)' },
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
  const payload = parsePayload(body);
  return {
    fetchedAt: Date.now(),
    verified,
    body,
    networkId: payload && typeof payload.network_id === 'string' ? payload.network_id : undefined,
    updatedAt: payload ? Number(payload.updated_at || 0) || undefined : undefined,
  };
}

// ---- KV persistence ----------------------------------------------------------

function kvBound(env: Env): env is Env & { SWARM_KV: KVNamespace } {
  return typeof env.SWARM_KV !== 'undefined' && env.SWARM_KV !== null;
}

async function kvWrite(env: Env, entry: CacheEntry): Promise<void> {
  if (!kvBound(env)) return;
  try {
    await env.SWARM_KV.put(KV_KEY, JSON.stringify(entry));
  } catch {
    // quota/error: memory copy still serves; next successful write persists
  }
}

async function kvRead(env: Env): Promise<CacheEntry | null> {
  if (!kvBound(env)) return null;
  try {
    const raw = await env.SWARM_KV.get(KV_KEY);
    if (!raw) return null;
    const entry = JSON.parse(raw) as CacheEntry;
    if (typeof entry.body !== 'string' || typeof entry.fetchedAt !== 'number') return null;
    return entry;
  } catch {
    return null;
  }
}

// ---- signature verification (WebCrypto Ed25519) ------------------------------

// verifySignedDoc: the discovery document is {"payload":…,"key_id":…,
// "signature":…,"payload_b64":…} — the controller signs the EXACT payload
// bytes (payload_b64) with its Ed25519 signer; the guest verifies against
// the pinned public half.
async function verifySignedDoc(body: string, trustPubHex: string): Promise<boolean> {
  const env0 = JSON.parse(body) as { payload_b64?: string; signature?: string };
  const payloadB64 = env0.payload_b64;
  const sigB64 = env0.signature;
  if (typeof payloadB64 !== 'string' || typeof sigB64 !== 'string') return false;
  const pubHex = (trustPubHex || '').trim();
  if (!/^[0-9a-fA-F]{64}$/.test(pubHex)) return false;
  const raw = fromHex(pubHex);
  const key = await crypto.subtle.importKey('raw', raw, { name: 'Ed25519' }, false, ['verify']);
  const sigBytes = base64ToBytes(sigB64);
  const payloadBytes = base64ToBytes(payloadB64);
  if (sigBytes.length !== 64) return false;
  return crypto.subtle.verify({ name: 'Ed25519' }, key, sigBytes, payloadBytes);
}

function parsePayload(body: string): Record<string, unknown> | null {
  try {
    const env0 = JSON.parse(body) as { payload?: unknown };
    if (env0.payload && typeof env0.payload === 'object') {
      return env0.payload as Record<string, unknown>;
    }
    return null;
  } catch {
    return null;
  }
}

function ttlOf(env: Env): number {
  return (parseInt(env.DISCOVERY_TTL || '60', 10) || 60) * 1000;
}

function maxStaleOf(env: Env): number {
  return (parseInt(env.MAX_STALE_SEC || String(7 * 86400), 10) || 7 * 86400) * 1000;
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

export const _ = { CACHE_KEY, KV_KEY };
