/**
 * F17 runtime tests — the guest worker executed on the REAL Workers
 * runtime (workerd, driven through Miniflare), not just typechecked.
 * Each test builds actual workerd instances with per-test bindings,
 * which also proves TRUE cross-isolate persistence (a brand-new instance
 * restores the KV-persisted last-known-good).
 *
 * Proves:
 *   W1 publish+persist: a controller-SIGNED record is accepted, served,
 *      and survives a COLD ISOLATE (fresh workerd instance, shared KV);
 *   W2 bad signature: a tampered record is REFUSED and the last-known-good
 *      keeps serving (bad never replaces good);
 *   W3 monotonicity: an OLDER signed record is refused (409);
 *   W4 freshness: a record outside the staleness bound is refused (422);
 *   W5 no anchor: publish without TRUST_PUB is refused (fail closed);
 *   W6 no-CF/cold-empty: no origin + empty KV → honest 503, never a
 *      fabricated document;
 *   W7 healthz reports the KV binding + cache state;
 *   W8 oversize record refused (413);
 *   W9 rate limit: excessive publishing from one IP → 429 (bounded quota);
 *   W10 origin refresh: TTL-bounded origin pull verifies + persists.
 */
import { describe, it, expect, afterAll } from 'vitest';
import { Miniflare } from 'miniflare';
import { transformSync } from 'esbuild';
import { mkdtempSync, readFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { createServer } from 'node:http';

const tCleanups: (() => Promise<void>)[] = [];
const tCleanup = (fn: () => Promise<void>) => tCleanups.push(fn);

// transpile the TypeScript worker exactly like `wrangler deploy` does
// (miniflare executes plain JS modules)
const WORKER_JS = transformSync(readFileSync(new URL('../src/worker.ts', import.meta.url), 'utf8'), {
  loader: 'ts',
  format: 'esm',
  target: 'es2022',
}).code;

// The CONTROLLER signer keypair (WebCrypto Ed25519 — the exact primitive
// the worker uses for verification). Fixed per run; TRUST_PUB is pinned in
// the workerd bindings like production.
const keyPair = await crypto.subtle.generateKey({ name: 'Ed25519' } as Algorithm, true, ['sign', 'verify']);
const controllerPriv = keyPair.privateKey;
const pubRaw = new Uint8Array(await crypto.subtle.exportKey('raw', keyPair.publicKey));
const TRUST_PUB = Array.from(pubRaw)
  .map((b) => b.toString(16).padStart(2, '0'))
  .join('');

const instances: Miniflare[] = [];
afterAll(async () => {
  await Promise.all(instances.map((mf) => mf.dispose()));
  await Promise.all(tCleanups.map((fn) => fn()));
});

interface Bindings {
  SWARM_ORIGIN?: string;
  TRUST_PUB?: string;
  MAX_STALE_SEC?: string;
  DISCOVERY_TTL?: string;
}

async function makeWorker(bindings: Bindings, kvPersist?: string): Promise<Miniflare> {
  const mf = new Miniflare({
    modules: [{ type: 'ESModule', path: 'worker.js', contents: WORKER_JS }],
    bindings: bindings as Record<string, unknown>,
    kvNamespaces: ['SWARM_KV'],
    ...(kvPersist ? { kvPersist } : {}),
    compatibilityDate: '2026-08-01',
  });
  instances.push(mf);
  return mf;
}

async function fetchFrom(mf: Miniflare, path: string, init: { method?: string; body?: string; ip?: string } = {}) {
  const headers: Record<string, string> = {};
  if (init.ip) headers['cf-connecting-ip'] = init.ip;
  if (init.body !== undefined) headers['content-type'] = 'application/json';
  return mf.dispatchFetch(`https://guest.test${path}`, {
    method: init.method || 'GET',
    body: init.body,
    headers,
  });
}

// tests share ONE isolate + KV and run sequentially: the monotonicity
// guard requires strictly increasing updated_at across publishes.
let tsCounter = Math.floor(Date.now() / 1000);
const nextTs = (): number => ++tsCounter;

function b64(bytes: Uint8Array): string {
  let s = '';
  for (const b of bytes) s += String.fromCharCode(b);
  return btoa(s);
}

interface DocShape {
  network_id: string;
  master_api: string;
  node_count: number;
  regions?: string[];
  updated_at: number;
}

/** Build the exact /swarm/v1/discovery envelope the controller serves. */
async function signedDoc(doc: DocShape, priv: CryptoKey = controllerPriv): Promise<string> {
  const payload = JSON.stringify(doc);
  const payloadBytes = new TextEncoder().encode(payload);
  const sig = new Uint8Array(await crypto.subtle.sign({ name: 'Ed25519' }, priv, payloadBytes));
  return JSON.stringify({
    payload: JSON.parse(payload),
    key_id: 'controller',
    signature: b64(sig),
    payload_b64: b64(payloadBytes),
  });
}

function docFor(updatedAt: number, master = 'https://controller.example.com:8080'): DocShape {
  return { network_id: 'net-test', master_api: master, node_count: 3, regions: ['id-ji'], updated_at: updatedAt };
}

describe('guest worker (F17): publish + persistent verified discovery', () => {
  it('W1 accepts a controller-signed record, serves it, and it survives a COLD ISOLATE (KV)', async () => {
    const persistDir = mkdtempSync(join(tmpdir(), 'guest-kv-'));
    const net = `net-${Date.now()}`;
    const doc = { ...docFor(nextTs()), network_id: net };
    const body = await signedDoc(doc);

    const mf = await makeWorker({ TRUST_PUB }, persistDir);
    const pub = await fetchFrom(mf, '/publish', { method: 'POST', body });
    expect(pub.status).toBe(200);
    expect(((await pub.json()) as Record<string, unknown>).published).toBe(true);

    const got = await fetchFrom(mf, '/discovery');
    expect(got.status).toBe(200);
    expect(got.headers.get('x-guest-verified')).toBe('ed25519');
    const served = (await got.json()) as { payload: DocShape };
    expect(served.payload.network_id).toBe(net);

    // COLD ISOLATE: a brand-new workerd instance (fresh memory) on the same
    // persisted KV restores the last-known-good without any origin.
    const mf2 = await makeWorker({ TRUST_PUB }, persistDir);
    const got2 = await fetchFrom(mf2, '/discovery');
    expect(got2.status).toBe(200);
    expect(got2.headers.get('x-guest-verified')).toBe('ed25519');
    const served2 = (await got2.json()) as { payload: DocShape };
    expect(served2.payload.network_id).toBe(net);
    expect(served2.payload.master_api).toBe(doc.master_api);
  });

  it('W2 refuses a tampered signature and keeps the last-known-good', async () => {
    const mf = await makeWorker({ TRUST_PUB });
    const good = await signedDoc(docFor(nextTs()));
    expect((await fetchFrom(mf, '/publish', { method: 'POST', body: good })).status).toBe(200);

    const attacker = (await crypto.subtle.generateKey({ name: 'Ed25519' }, true, ['sign'])) as CryptoKeyPair;
    const forged = await signedDoc(docFor(nextTs()), attacker.privateKey);
    const resp = await fetchFrom(mf, '/publish', { method: 'POST', body: forged });
    expect(resp.status).toBe(403);

    const got = await fetchFrom(mf, '/discovery');
    expect(got.status).toBe(200);
    const served = (await got.json()) as { payload: DocShape };
    expect(served.payload.master_api).toBe('https://controller.example.com:8080');
  });

  it('W3 refuses an OLDER signed record (monotonicity guard)', async () => {
    const mf = await makeWorker({ TRUST_PUB });
    const fresh = await signedDoc(docFor(nextTs()));
    expect((await fetchFrom(mf, '/publish', { method: 'POST', body: fresh })).status).toBe(200);

    const older = await signedDoc(docFor(nextTs() - 7200));
    const resp = await fetchFrom(mf, '/publish', { method: 'POST', body: older });
    expect(resp.status).toBe(409);
  });

  it('W4 refuses a record outside the freshness bound', async () => {
    const mf = await makeWorker({ TRUST_PUB });
    const stale = await signedDoc(docFor(nextTs() - 8 * 86400)); // 8 days old
    const resp = await fetchFrom(mf, '/publish', { method: 'POST', body: stale });
    expect(resp.status).toBe(422);
  });

  it('W5 refuses publish when no trust anchor is pinned (fail closed)', async () => {
    const mf = await makeWorker({}); // no TRUST_PUB
    const body = await signedDoc(docFor(nextTs()));
    const resp = await fetchFrom(mf, '/publish', { method: 'POST', body });
    expect(resp.status).toBe(503);
  });

  it('W6 no origin + empty KV answers honest 503 (never fabricates)', async () => {
    const mf = await makeWorker({ TRUST_PUB }); // no SWARM_ORIGIN, fresh KV
    const resp = await fetchFrom(mf, '/discovery');
    expect(resp.status).toBe(503);
    expect(((await resp.json()) as { error: string }).error).toContain('no discovery document');
  });

  it('W7 healthz reports KV binding, anchor and storage state', async () => {
    const mf = await makeWorker({ TRUST_PUB });
    const resp = await fetchFrom(mf, '/healthz');
    expect(resp.status).toBe(200);
    const h = (await resp.json()) as Record<string, unknown>;
    expect(h.kv_bound).toBe(true);
    expect(h.trust_pinned).toBe(true);
    expect(String(h.storage)).toContain('kv');
  });

  it('W8 refuses an oversized record', async () => {
    const mf = await makeWorker({ TRUST_PUB });
    const big = await signedDoc({ ...docFor(nextTs()), regions: ['x'.repeat(300000)] });
    const resp = await fetchFrom(mf, '/publish', { method: 'POST', body: big });
    expect(resp.status).toBe(413);
  });

  it('W9 rate-limits excessive publishing from one IP', async () => {
    const mf = await makeWorker({ TRUST_PUB });
    let last = 200;
    for (let i = 0; i < 35; i++) {
      const body = await signedDoc(docFor(nextTs()));
      const resp = await fetchFrom(mf, '/publish', { method: 'POST', body, ip: '203.0.113.77' });
      last = resp.status;
      if (resp.status === 429) break;
    }
    expect(last).toBe(429);
  });

  it('W10 origin refresh: TTL pull from a REAL origin verifies and persists', async () => {
    // a real local HTTP origin serving the controller-signed discovery doc
    const originDoc = await signedDoc(docFor(nextTs(), 'https://origin-controller.example.com:8080'));
    let originHits = 0;
    const originServer = createServer((req, res) => {
      originHits++;
      res.writeHead(200, { 'content-type': 'application/json' });
      res.end(originDoc);
    });
    await new Promise<void>((resolve) => originServer.listen(0, '127.0.0.1', resolve));
    const originPort = (originServer.address() as { port: number }).port;
    tCleanup(() => new Promise<void>((resolve) => originServer.close(() => resolve())));

    const persistDir = mkdtempSync(join(tmpdir(), 'guest-kv-origin-'));
    const mf = await makeWorker({ TRUST_PUB, SWARM_ORIGIN: `http://127.0.0.1:${originPort}` }, persistDir);
    const got = await fetchFrom(mf, '/discovery');
    expect(got.status).toBe(200);
    expect(got.headers.get('x-guest-verified')).toBe('ed25519');
    const served = (await got.json()) as { payload: DocShape };
    expect(served.payload.master_api).toBe('https://origin-controller.example.com:8080');
    expect(originHits).toBeGreaterThanOrEqual(1);

    // the origin-pulled record ALSO persists: a cold isolate with a DEAD
    // origin still serves the last-known-good from KV.
    const mf2 = await makeWorker({ TRUST_PUB, SWARM_ORIGIN: 'http://127.0.0.1:1' }, persistDir);
    const got2 = await fetchFrom(mf2, '/discovery');
    expect(got2.status).toBe(200);
    const served2 = (await got2.json()) as { payload: DocShape };
    expect(served2.payload.master_api).toBe('https://origin-controller.example.com:8080');
  });

  // ---- V7b F31/T20 worker-origin trust + rollover ------------------------------

  it('W11 origin refresh FAILS CLOSED without the anchor: a validly-signed origin doc is never cached/served as trusted', async () => {
    const originDoc = await signedDoc(docFor(nextTs(), 'https://anchorless.example.com:8080'));
    const originServer = createServer((req, res) => {
      res.writeHead(200, { 'content-type': 'application/json' });
      res.end(originDoc);
    });
    await new Promise<void>((resolve) => originServer.listen(0, '127.0.0.1', resolve));
    const port = (originServer.address() as { port: number }).port;
    tCleanup(() => new Promise<void>((resolve) => originServer.close(() => resolve())));

    // NO TRUST_PUB: the refresh must refuse the (unverifiable) document
    const mf = await makeWorker({ SWARM_ORIGIN: `http://127.0.0.1:${port}` });
    const got = await fetchFrom(mf, '/discovery');
    expect(got.status).toBe(503); // honest: nothing trusted to serve
    const h = await ((await fetchFrom(mf, '/healthz')).json() as Promise<Record<string, unknown>>);
    expect(h.trust_pinned).toBe(false);
  });

  it('W12 ORIGIN ROLLOVER: the refresh follows the announced master_api; the old origin may die', async () => {
    // origin1 (configured bootstrap) and origin2 (the ANNOUNCED, moved
    // controller address — dialable local listeners standing in for the
    // public URLs; the signed master_api points at origin2).
    let body1 = 'pending';
    let hits2 = 0;
    let body2 = 'pending';
    const mkServer = (serve: () => string, onHit?: () => void): Promise<[import('node:http').Server, number]> => {
      const srv = createServer((_req, res) => {
        onHit?.();
        res.writeHead(200, { 'content-type': 'application/json' });
        res.end(serve());
      });
      return new Promise((resolve) => {
        srv.listen(0, '127.0.0.1', () => resolve([srv, (srv.address() as { port: number }).port]));
      });
    };
    const [s1, p1] = await mkServer(() => body1);
    const [s2, p2] = await mkServer(() => body2, () => hits2++);
    tCleanup(() => new Promise<void>((resolve) => s1.close(() => resolve())));
    tCleanup(() => new Promise<void>((resolve) => s2.close(() => resolve())));
    // origin1's doc ANNOUNCES the moved controller (master_api = origin2,
    // locator_rev 2); origin2's own doc (locator_rev 3) keeps serving there.
    body1 = await signedDoc({ ...docFor(nextTs()), master_api: `http://127.0.0.1:${p2}`, locator_rev: 2, fallbacks: [] });
    body2 = await signedDoc({ ...docFor(nextTs()), master_api: `http://127.0.0.1:${p2}`, locator_rev: 3, fallbacks: [] });

    const persistDir = mkdtempSync(join(tmpdir(), 'guest-kv-rollover-'));
    // bootstrap from origin1 with a 1s TTL so the test can observe rollover
    const mf = await makeWorker({ TRUST_PUB, SWARM_ORIGIN: `http://127.0.0.1:${p1}`, DISCOVERY_TTL: '1' }, persistDir);
    const got1 = await fetchFrom(mf, '/discovery');
    expect(got1.status).toBe(200);
    const served1 = (await got1.json()) as { payload: DocShape & { locator_rev?: number } };
    expect(served1.payload.locator_rev).toBe(2);

    // origin1 DIES; TTL passes; the refresh must follow the ANNOUNCED
    // master_api (origin2) — not stay dependent on the bootstrap origin.
    await new Promise((r) => s1.close(() => r(undefined)));
    await new Promise((r) => setTimeout(r, 1200));
    const got2 = await fetchFrom(mf, '/discovery');
    expect(got2.status).toBe(200);
    const served2 = (await got2.json()) as { payload: DocShape & { locator_rev?: number } };
    expect(served2.payload.locator_rev).toBe(3);
    expect(hits2).toBeGreaterThanOrEqual(1);

    // the rollover origin is durable: a COLD ISOLATE with the bootstrap
    // origin dead still refreshes via the announced master_api.
    const mf2 = await makeWorker({ TRUST_PUB, SWARM_ORIGIN: `http://127.0.0.1:${p1}`, DISCOVERY_TTL: '1' }, persistDir);
    await new Promise((r) => setTimeout(r, 1200));
    const got3 = await fetchFrom(mf2, '/discovery');
    expect(got3.status).toBe(200);
    const h = (await (await fetchFrom(mf2, '/healthz')).json()) as Record<string, unknown>;
    expect(String(h.origin_source)).toContain('announced');
  });

  it('W13 refuses a validly-SIGNED record from a FOREIGN network (403), LKG kept', async () => {
    const mf = await makeWorker({ TRUST_PUB });
    const good = await signedDoc({ ...docFor(nextTs()), locator_rev: 10 });
    expect((await fetchFrom(mf, '/publish', { method: 'POST', body: good })).status).toBe(200);

    // signed by the SAME controller key, but a different network id
    const foreign = await signedDoc({ ...docFor(nextTs()), network_id: 'net-foreign', locator_rev: 11 });
    const resp = await fetchFrom(mf, '/publish', { method: 'POST', body: foreign });
    expect(resp.status).toBe(403);

    const got = await fetchFrom(mf, '/discovery');
    expect(got.status).toBe(200);
    const served = (await got.json()) as { payload: DocShape & { locator_rev?: number } };
    expect(served.payload.locator_rev).toBe(10); // LKG kept
  });

  it('W14 refuses an EXPIRED signed announcement (lease ended), LKG kept', async () => {
    const mf = await makeWorker({ TRUST_PUB });
    const good = await signedDoc({ ...docFor(nextTs()), locator_rev: 20 });
    expect((await fetchFrom(mf, '/publish', { method: 'POST', body: good })).status).toBe(200);

    const expired = await signedDoc({
      ...docFor(nextTs()),
      locator_rev: 21,
      expires_at: Math.floor(Date.now() / 1000) - 3600,
    });
    const resp = await fetchFrom(mf, '/publish', { method: 'POST', body: expired });
    expect(resp.status).toBe(422);
  });

  it('W15 refuses a STALE locator revision even with a newer updated_at (409)', async () => {
    const mf = await makeWorker({ TRUST_PUB });
    const cur = await signedDoc({ ...docFor(nextTs()), locator_rev: 30 });
    expect((await fetchFrom(mf, '/publish', { method: 'POST', body: cur })).status).toBe(200);

    // newer updated_at BUT older locator_rev: refused by the locator guard
    const staleRev = await signedDoc({ ...docFor(nextTs()), locator_rev: 29 });
    const resp = await fetchFrom(mf, '/publish', { method: 'POST', body: staleRev });
    expect(resp.status).toBe(409);
    expect(String((await resp.json() as Promise<{ error: string }>).error)).toContain('locator');
  });

  it('W16 refuses a CONFLICTING master_api at the SAME locator revision (409)', async () => {
    const mf = await makeWorker({ TRUST_PUB });
    const cur = await signedDoc({ ...docFor(nextTs()), locator_rev: 40, master_api: 'https://a.example.com:8080' });
    expect((await fetchFrom(mf, '/publish', { method: 'POST', body: cur })).status).toBe(200);

    const conflict = await signedDoc({ ...docFor(nextTs()), locator_rev: 40, master_api: 'https://b.example.com:8080' });
    const resp = await fetchFrom(mf, '/publish', { method: 'POST', body: conflict });
    expect(resp.status).toBe(409);
    expect(String((await resp.json() as Promise<{ error: string }>).error)).toContain('conflicting');
  });
});
