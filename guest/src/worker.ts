/**
 * SpeedtestServerSwarm Guest Controller — Cloudflare Worker (Free tier).
 *
 * Two surfaces, one contract:
 *
 * 1. Control plane (metadata ONLY): `/__guest/v1/*` proxies a bounded,
 *    unauthenticated-safe subset (health, discovery JSON) to the Swarm
 *    node's public control API. No OS commands, no enrollment authority,
 *    no secrets — the guest is a low-trust bridge (contract §9).
 *
 * 2. Measurement lanes (DIRECT EDGE): `__down` / `__up` serve payload
 *    bytes DIRECTLY from the Cloudflare edge to the official web client
 *    (307 handoff from the node's HTTP surface). The node never relays
 *    these bytes (LARANGAN RELAY — payload must not transit the VPS NIC).
 */

const DOWN_PATHS = ['/__down', '/download'];
const UP_PATHS = ['/__up', '/upload'];

// 128 MiB cap per single request (upstream worker parity, subrequest cap).
const MAX_BYTES = 128 * 1024 * 1024;

export interface Env {
  SWARM_ORIGIN?: string; // e.g. https://speedtest.lumajangnetworks.my.id:8080
}

export default {
  async fetch(req: Request, env: Env, ctx: ExecutionContext): Promise<Response> {
    const url = new URL(req.url);
    const path = url.pathname;

    // ---- control plane (metadata only, bounded) ----
    if (path.startsWith('/__guest/v1/')) {
      if (!env.SWARM_ORIGIN) {
        return json({ error: 'guest not configured' }, 503);
      }
      // EXPLICIT ALLOWLIST (S05 fix): the guest proxies only these GET
      // discovery endpoints. Anything else under /__guest/v1/* —
      // including POST enroll or any other method — is denied 403.
      // The proxy is never a generic prefix-forwarder.
      const ALLOWED = new Set(['/__guest/v1/health', '/__guest/v1/manifest', '/__guest/v1/members']);
      if (!ALLOWED.has(path) || req.method !== 'GET') {
        return json({ error: 'endpoint not allowed through guest' }, 403);
      }
      const target = env.SWARM_ORIGIN.replace(/\/$/, '') + path.replace('/__guest/v1', '/swarm/v1');
      try {
        const upstream = await fetch(target, {
          method: 'GET',
          headers: { 'user-agent': 'speedtestserver-guest/1.0' },
          signal: AbortSignal.timeout(5000),
        });
        const body = await upstream.text();
        if (body.length > 64 * 1024) {
          return json({ error: 'metadata too large' }, 502);
        }
        return new Response(body, {
          status: upstream.status,
          headers: { 'content-type': 'application/json', 'cache-control': 'no-store' },
        });
      } catch (e) {
        return json({ error: 'swarm origin unreachable' }, 502);
      }
    }

    // ---- measurement lanes (direct edge payload) ----
    if (req.method === 'GET' && DOWN_PATHS.includes(path)) {
      const size = Math.min(parseInt(url.searchParams.get('size') || '104857600', 10) || 0, MAX_BYTES);
      if (size <= 0 || size > MAX_BYTES) {
        return new Response(null, { status: 400 });
      }
      return new Response(generatePayload(size, 1048576), {
        status: 200,
        headers: {
          'content-type': 'application/octet-stream',
          'cache-control': 'no-store, no-cache',
          'content-length': String(size),
        },
      });
    }

    if (req.method === 'POST' && UP_PATHS.includes(path)) {
      // drain the upload directly at the edge; report the byte count
      let received = 0;
      const reader = req.body?.getReader();
      if (reader) {
        for (;;) {
          const { done, value } = await reader.read();
          if (done) break;
          received += value?.length ?? 0;
          if (received > MAX_BYTES) {
            return new Response(null, { status: 413 });
          }
        }
      }
      return new Response(`size=${received}\n`, {
        status: 200,
        headers: { 'content-type': 'text/plain; charset=UTF-8', 'cache-control': 'no-store' },
      });
    }

    return json({ guest: 'speedtestserver-guest', lanes: ['/__down', '/__up', '/__guest/v1/*'] }, 404);
  },
};

function json(obj: unknown, status: number): Response {
  return new Response(JSON.stringify(obj), {
    status,
    headers: { 'content-type': 'application/json', 'cache-control': 'no-store' },
  });
}

// Deterministic printable-ASCII payload chunks (matches the node pool
// semantics; content is not secret and need not be identical byte-for-byte).
function generatePayload(total: number, chunkSize: number): ReadableStream<Uint8Array> {
  const chunk = new Uint8Array(chunkSize);
  let seed = 0x9e3779b9;
  for (let i = 0; i < chunkSize; i++) {
    seed ^= seed << 13; seed >>>= 0;
    seed ^= seed >>> 17;
    seed ^= seed << 5; seed >>>= 0;
    chunk[i] = 0x20 + (seed % 0x5f);
  }
  let remaining = total;
  return new ReadableStream<Uint8Array>({
    pull(controller) {
      if (remaining <= 0) {
        controller.close();
        return;
      }
      const n = Math.min(remaining, chunkSize);
      remaining -= n;
      controller.enqueue(chunk.subarray(0, n));
    },
  });
}
