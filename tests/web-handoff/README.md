# tests/web-handoff — lab for the web handoff (307)

**Class: LAB.** Runs here are never `PASS_REAL`. Nothing in this directory is
part of the product or of a release.

One command runs the archived official speedtest.net page in a stock browser
against three "physical nodes" in separate network namespaces, with the
handoff of [docs/architecture/web-handoff-307.md](../../docs/architecture/web-handoff-307.md),
and has the project's own `sessioneval judge` (unmodified) judge the session.

```
sudo -E ./run.sh chromium 01 12 02 012
sudo -E ./run.sh firefox base 012
python3 tools/report.py table /tmp/web-handoff/runs/*
```

Results go to `$OUT/runs/<client>-<combination>/` (default `/tmp/web-handoff`):
`summary.json`, `evaluator.json`, `vps*.jsonl` (node metrics), `wan.json`
(bytes per pair of machines), `client.json`, screenshots.

## Needs

- Linux amd64, root, `/dev/net/tun`, overlayfs. About 1 GB of memory.
- Go 1.24 or newer. The two Go programs here are separate modules, so the
  repository's own Go 1.23 build, vet and CI never see them.
- Python 3 with `pyroute2`, `openssl`, Node.js.
- Playwright 1.63.0 with its browsers: `cd client && npm install && npx playwright install`.
  An existing installation works through `NODE_PATH` and `PLAYWRIGHT_BROWSERS_PATH`.

No internet access is needed or used: the client namespace has no route out.

## Clients

| Argument | What runs | What it can show |
|---|---|---|
| `chromium` | stock Chromium | Chrome and the other Chromium browsers except Edge |
| `edge` | Chromium with Edge's user agent | the engine's Edge rule: upload over WebSocket |
| `mobile` | Chromium with a phone user agent and screen | the engine's phone rule: no upload stage |
| `firefox` | Playwright's Firefox build | Gecko |
| `webkit` | Playwright's WebKit build for Linux | the WebKit engine, **not** Safari: Apple's network stack is different |
| `netgauge` | a small protocol replay, not an official client | that the native lane is untouched while the handoff is on |

The official CLI cannot run here: it checks the licence key in the answer of
Ookla's live configuration service, and the archived answer has it redacted.
Use the project's nonpublishing lane (V45 P1) on the real nodes for that.

## What is real and what is not

Real: the browser, the official page and engine (SDK 3.1.3, sha256 checked),
the clicks, the repository's native server and web lane, TCP, TLS, HTTP/2, the
evaluator.

Lab stand-ins that must never reach production:

- throwaway CA and certificates, `/etc/hosts` of the client namespace;
- `client/stub.js` in place of www.speedtest.net; saving a result is refused;
- `labnode`: the dispatcher and the metadata channel (plain HTTP, unsigned);
- `wan`: 60 ms round trip and 100 Mbps per node and direction by default.

## Combinations

Digits are the nodes that carry payload: `1` VPS-1 (server 75239), `0` VPS-0,
`2` VPS-2. `base` switches the handoff off, VPS-1 serves alone. In `02` the
registered endpoint only answers 307 and carries no payload.
