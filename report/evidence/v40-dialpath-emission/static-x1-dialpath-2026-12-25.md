# V40 static deep-dive — X1 anchors in the official CLI 1.3.0.102 dial/connection path (2026-12-25)

Class: STATIC-OBSERVED (pinned binary `84645c4e3daa44787ede1dc8225abcbbbc71b42703634a1dea3bf1bf1b63442f`,
full objdump 388,340 listing lines; zero execution; AUD-36/44 held).
Companion to V39 F-4/F-5 (`docs/research/official-client-crossplatform-and-dialpath-research.md`);
this session pushes the X1/X2-relevant machinery one level deeper.

## 1. The connection-strategy architecture (the multi-server engine's runtime classes)

RTTI (Itanium) + vtables recovered via R_X86_64_RELATIVE relocation walk:

| Class | typeinfo-name vaddr | vtable | methods |
|---|---|---|---|
| `Ookla::ConnectionStrategy` (base) | 0x191170 | abstract | — |
| `Ookla::RoundRobinConnectionStrategy` | 0x190dc0 | 0x1fab18 | 0x87e46/0x87e70 (dtors), **0xa0d08 (+2)**, **0x9797c (+3)** |
| `Ookla::SameServerConnectionStrategy` | 0x1911a0 | 0x1fae00 | 0x87dfe/0x87e28 (dtors), **0xa3bbe (+2)**, **0xa3932 (+3)** |
| `Ookla::DnsQueryRecorder` | 0x18fd60 | 0x1f9de8 | 0x6e726/0x6e774/0x73d06/0x73f0e/0x74066 |

Findings:

1. **`SameServerConnectionStrategy` vtable+2 (0xa3bbe) unconditionally THROWS**
   `"SameServerConnectionStrategy may only be used to reconnect"` (string 0x1a2104;
   throw helper 0xa39d0 called with line constant 0x14). The class is a
   RECONNECT-SCOPED pin: it cannot be used to open fresh connections; its +3
   method (0xa3932) is a setter that copies a 0xF0-byte server record into
   `this+0` and `this+8` and flags `this[0]=1`, `this[0xf0]=0` — i.e. it is
   GIVEN the server to pin.
2. **Config-level scope validation** (parser 0x70359 region): types
   `single-server` (0x1a0520), `round-robin` (0x1a052e, knobs `skip`
   0x1a053a / `numServers` 0x1a053f), `same-server` (0x1a054a). The
   `same-server` type is rejected unless the scope enum == 2, with the error
   `"Connection strategy 'same-server' is only valid for the reconnect scope"`
   (0x1a0556) — scopes: initial / scaled / reconnect (2 = reconnect). None of
   these keys exist in the live config (V40 passive probe, again UNMET).
3. **1.2.0 delta:** `RoundRobinConnectionStrategy`/`SameServerConnectionStrategy`
   RTTI exist in 1.2.0 as well (V38 finding, re-confirmed); the vocabulary
   expansion (`reconnectionStrategy`, `firstServerIndex`, `serverCount`,
   per-stage `connectionStrategy`) is 1.3.0-only (V38-3).

## 2. The dial layer (one connection)

Function 0x107dfe–0x108a37 (the dial-setup state machine; V39's "fn
0x10655e–0x108b00" resolves into TWO adjacent machines — 0x10655e–0x10748a
handshake/async-wait machine and 0x107dfe–0x108a37 dial-setup machine):

1. **Per-connect retry budget 6** (V39-7 re-confirmed at instruction level):
   counter byte at `this+0x9`; `cmp $0x5,%cl; ja bail` at 0x1089a3; on
   exhaustion the dial returns status **7**.
2. **Retryable status 0x51** — the ONLY status that enters the retry loop
   (0x108985: `cmp $0x51,%r15d; jne return`). Producer chain: 0x104629 walks
   the per-family resolution/attempt cache list at `ctx+0x138[family]`
   (entry type tag 0x208d80, key match via 0xcdfbe, flags `+0x24 & 3`, status
   int at `+0x10`, result ptr at `+0`): a matching entry with status 0 and a
   NULL result is classified **0x51 = "pending, come back later"** (0x10467f:
   `test %eax,%eax; mov $0x51,%edx; cmove %edx,%eax`). The 6-attempt budget is
   therefore primarily an ASYNC-RESOLUTION/attempt wait loop, not a
   refusal-retry loop.
3. **ECONNREFUSED is NOT retryable at the dial layer**: the errno classifier
   at 0x107de4 accepts only codes {9, 32, 40, 52} (bitmask
   0xc00100100000200, bounds check `cmp $0x3b`) as retryable;
   `connect()` failures surface through the wrapper at 0x95c1e which reads
   errno (0x1724a7 = `__errno_location`), treats 0 and EINPROGRESS (0x73) as
   "async continue" (0x95d45: timeout math, 0x3b9aca00 = 1e9 ns), and
   otherwise builds the `"Connect failed"` error (string 0x1a1360).
   A refused connect therefore fails the dial FAST and the decision moves
   to the caller.
4. **Happy-Eyeballs is family-scoped**: the per-family preference objects are
   read from `ctx+0x108` / `ctx+0x120` / fallback slots `ctx+0x20` (family 1)
   / `ctx+0x10` (0x107e94–0x107ecf); candidates are allocated per attempt
   (0xa0 bytes; transport impl pointer from the 16-byte-stride table at
   0x1fdc80 stored at cand+0x68; three endpoint copies at cand+0x50/+0x58/
   +0x60). Additional raced candidates are added only while remaining-count
   gates hold (`[r12]+0xc > 0` and `rbx+0xae0+8 > 0`, 0x1080b3–0x1080ed),
   logging `"adding happy eyeballs failed -> %d"` (0x1ac3bc) otherwise.
   Loop-entry log label: `cf_setup_connect` (0x1ac367) with the family byte.

## 3. The resolver — pin-first is a STRUCTURAL default in 1.3.0 (NEW)

Resolver function 0x96316 (contains the `DnsQueryRecorder` "Resolved address
%d: %s" logging at 0x96b3b):

- **Address-consideration limit: DEFAULT 1** — `movl $0x1,-0x388(%rbp)`
  (0x9634e), overridden to `ctx+0x98` only when flag `ctx+0x9d` is set
  (0x9635d–0x9636c). The walk loop is bounded by this limit
  (`cmp %ecx,-0x388(%rbp); jle done`, 0x96382).
- The FULL resolved list is still enumerated and logged by the recorder
  (every "Resolved address %d: %s"), but only the first N (default 1)
  addresses feed the dial machinery.
- Consequence: **B4 pin-first is structurally preserved in 1.3.0 at the
  resolver layer** — this upgrades the V39 X3 prior ("pin-first likely
  preserved") to a resolver-level structural fact. It also sharpens X1: the
  S3-class failover (1.2.0 wire-proven) must live ABOVE the resolver limit
  (per-family cache status marking / next-entry advance on refusal), which is
  exactly what the X1 runtime run must observe.

## 4. X1/X2 implications (honest static verdict)

- **X1 (mid-session refusal under multi-A)**: remains RUNTIME-DECISIVE. The
  static facts now CONSTRAIN the answer space: per-connection resolution with
  a default limit of 1 + per-family attempt cache with status fields means a
  mid-session refusal either (a) poisons the cache entry for that address so
  subsequent dials advance to the next A record (per-dial failover — the
  zero-relay steering primitive), or (b) leaves each new dial to re-attempt
  the refused address, burn its 6-budget on 0x51-class waits, and surface the
  failure to the stage layer (session-abort class, X2). Both remain possible;
  no static evidence selects between them.
- **X2 (single-A mid-session refusal)**: same decision point minus the
  fallback address — the stage layer's handling of a failed dial (retry vs
  abort) is the open surface.
- **New anchors for the post-ratification runtime run**: resolver limit-1
  default; per-family cache at `ctx+0x138[family]`; dial status 7 = budget
  exhausted; 0x51 = pending-class; `cf_setup_connect` / `retrying connect,
  %d. time` / `Resolved address %d: %s` / `Connect failed` log lines are the
  client-side observables to capture per scenario.

## 5. Method notes (limits)

- Analysis is disassembly-level on the stripped static-PIE binary; function
  boundaries were recovered heuristically (ret/nop boundaries); the async
  callback registration pattern (indirect GOT-slot calls, e.g. the 0x208e80
  slot at 0x10803f) prevented full caller-side tracing of the stage layer in
  this session's budget — recorded as an honest method limit, not a claim.
- macOS/win64 binaries were NOT re-disassembled this session (V39 F-2/F-3
  stand); the resolver-limit finding is Linux 1.3.0.102-specific until
  cross-checked.
