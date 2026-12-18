import hashlib, json, os, sys, urllib.request

FILES = []
OPS = {}
EXPECTED = {}
FILES.append('internal/native/netgauge.go')
EXPECTED['internal/native/netgauge.go'] = 'cbf7def89a67b01cb027b28ce8cb09d028346613b045447294afcecfd9f084ee'
OPS['internal/native/netgauge.go'] = [
    (
        337,
        (
            '\t\t\t//// (flaky TestV27TCPStatsTerminalReplacementReason under\n\t\t\t// -race). Residual window, documented: a write that FAILS\n\t\t\t// while a terminal snapshot is already in flight can be\n\t\t\t// over-count'
            'ed by 1 in the diagnostic event \u2014 never the\n\t\t\t// wire behavior. No I/O under the observation mutex.\n'
        )
        ,
        (
            '\t\t// (flaky TestV27TCPStatsTerminalReplacementReason under\n\t\t// -race). Residual window, documented: a write that FAILS\n\t\t// while a terminal snapshot is already in flight can be\n\t\t// over-counted by '
            '1 in the diagnostic event \u2014 never the\n\t\t// wire behavior. No I/O under the observation mutex.\n'
        )
        ,
    ),
]

FILES.append('internal/native/netgauge_v27_test.go')
EXPECTED['internal/native/netgauge_v27_test.go'] = 'f91ce585de30662ed8f1ec2c33edaa834c8eefd9f356d6f20c324fd5191eb2df'
OPS['internal/native/netgauge_v27_test.go'] = [
    (
        5,
        ''
        ,
        '\t"net"\n'
        ,
    ),
    (
        117,
        'func TestV27TCPStatsTerminalReplacementReason(t *testing.T) {\n'
        ,
        (
            'func TestV27TCPStatsSecondStreamCommandDiscarded(t *testing.T) {\n\t// CORRECTED differential (2026-12-19): a second UPLOAD_STATS on a\n\t// connection with an active TCP stream is DISCARDED \u2014 no second\n\t'
            "// ack, no replacement, no 'replaced' terminal. The stream runs\n\t// until the client hangs up, which leaves the 'client-close'\n\t// terminal (V27 \xa74.3 observation intact).\n"
        )
        ,
    ),
    (
        145,
        '\t// a second UPLOAD_STATS REPLACES the active stream: the first stream\n\t// must leave a "replaced" terminal.\n'
        ,
        '\t// a second UPLOAD_STATS must be DISCARDED: no second ack line.\n'
        ,
    ),
    (
        150,
        ''
        ,
        (
            "\tc.SetReadDeadline(time.Now().Add(1200 * time.Millisecond))\n\tfor {\n\t\tline, err := br.ReadString('\\n')\n\t\tif err != nil {\n\t\t\tif ne, ok := err.(net.Error); ok && ne.Timeout() {\n\t\t\t\tbreak // still streami"
            'ng, connection open \u2014 correct\n\t\t\t}\n\t\t\tt.Fatalf("connection must stay open after a discarded second stream, got %v", err)\n\t\t}\n\t\tif strings.TrimSpace(line) == `{"t":"u"}` {\n\t\t\tt.Fatal("a second UPLOAD_S'
            'TATS must NOT be acked (discard semantics)")\n\t\t}\n\t}\n\tc.Close() // mid-stream client hangup\n\n'
        )
        ,
    ),
    (
        151,
        '\tvar replaced map[string]any\n'
        ,
        '\tvar terminal map[string]any\n'
        ,
    ),
    (
        154,
        '\t\t\tif r, _ := tm["reason"].(string); r == "replaced" {\n\t\t\t\treplaced = tm\n'
        ,
        '\t\t\tif r, _ := tm["reason"].(string); r == "client-close" {\n\t\t\t\tterminal = tm\n'
        ,
    ),
    (
        158,
        '\t\tif replaced != nil {\n'
        ,
        '\t\tif terminal != nil {\n'
        ,
    ),
    (
        163,
        '\tif replaced == nil {\n\t\tt.Fatal("the replaced stream must leave a \'replaced\' terminal")\n'
        ,
        '\tif terminal == nil {\n\t\tt.Fatal("the hung-up stream must leave a \'client-close\' terminal")\n'
        ,
    ),
    (
        166,
        '\tif got, _ := replaced["lines"].(float64); int(got) < 1 {\n\t\tt.Fatalf("replaced terminal lines = %v, want >= 1 (frames that actually landed)", replaced["lines"])\n'
        ,
        (
            '\tif got, _ := terminal["lines"].(float64); int(got) < 1 {\n\t\tt.Fatalf("client-close terminal lines = %v, want >= 1 (frames that actually landed)", terminal["lines"])\n\t}\n\tfor _, tm := range collectStats'
            'Terminals(t, metrics) {\n\t\tif r, _ := tm["reason"].(string); r == "replaced" {\n\t\t\tt.Fatalf("no \'replaced\' terminal may exist on the TCP lane (discard semantics): %v", tm)\n\t\t}\n'
        )
        ,
    ),
]

FILES.append('internal/native/v21_differential_test.go')
EXPECTED['internal/native/v21_differential_test.go'] = '84ee73aef100c32ed1fddf7892645bc144e8619b5ef89aa4b2bd6d2ed5ed11cb'
OPS['internal/native/v21_differential_test.go'] = [
    (
        11,
        '\t"io"\n'
        ,
        ''
        ,
    ),
    (
        13,
        ''
        ,
        '\t"path/filepath"\n'
        ,
    ),
    (
        147,
        (
            'func TestTCPUploadStatsQuietNoLinesNoClose(t *testing.T) {\n\t// REVERIFIED differential (2026-12-16, pinned 2.11.5.2): a quiet\n\t// session (no attributed bytes) gets the ack, NO data lines and NO\n\t// c'
            'lose \u2014 the old test accepted ANY read error as "closed", which\n\t// let a read TIMEOUT pass as closure (audit R-class finding).\n'
        )
        ,
        'func quietStreamCloseDelay(t *testing.T, durMs int64) (closeAfterMs int64, lines int) {\n\tt.Helper()\n'
        ,
    ),
    (
        156,
        '\tc.SetDeadline(time.Now().Add(4 * time.Second))\n'
        ,
        '\tc.SetDeadline(time.Now().Add(6 * time.Second))\n'
        ,
    ),
    (
        160,
        '\tif _, err := c.Write([]byte("UPLOAD_STATS 400 100 0\\n")); err != nil {\n'
        ,
        '\tif _, err := c.Write([]byte(fmt.Sprintf("UPLOAD_STATS %d 100 0\\n", durMs))); err != nil {\n'
        ,
    ),
    (
        168,
        (
            '\t// A read TIMEOUT is now the EXPECTED state (the pinned reference\n\t// does NOT close a quiet stats connection); an EOF/RST here would be\n\t// the divergence.\n\tc.SetReadDeadline(time.Now().Add(1200 * t'
            'ime.Millisecond))\n\tbuf := make([]byte, 64)\n\tn, err := br.Read(buf)\n\tif err == nil {\n\t\tt.Fatalf("no data lines over TCP without attributed bytes, got %q", buf[:n])\n'
        )
        ,
        (
            '\t// CORRECTED differential (re-run 2026-12-19 against the re-verified\n\t// pinned 2.11.5.2; evidence report/evidence/v31b-differential-rerun/):\n\t// a quiet (b=0) TCP stats stream closes cleanly at EXAC'
            'TLY dur/4 \u2014\n\t// the V25 "no close" observation was an invalid-UUID probe artifact\n\t// (%02d rendered 13-char UUID groups; ack ERROR; session never\n\t// started). The old test pinned that disproven clai'
            'm.\n\tstart := time.Now()\n\tc.SetReadDeadline(start.Add(4 * time.Second))\n\tfor {\n\t\tline, err := br.ReadString(\'\\n\')\n\t\tif err == nil {\n\t\t\tif strings.TrimSpace(line) != "" {\n\t\t\t\tlines++\n\t\t\t}\n\t\t\tcontinue\n\t\t'
            '}\n\t\tif ne, ok := err.(net.Error); ok && ne.Timeout() {\n\t\t\tt.Fatalf("quiet stream (dur=%dms) not closed within 4s", durMs)\n\t\t}\n\t\t// EOF (clean close) or RST both prove the close; only the\n\t\t// close is'
            ' asserted here \u2014 the terminal event reason is\n\t\t// covered by the diagnostics test below.\n\t\treturn time.Since(start).Milliseconds(), lines\n'
        )
        ,
    ),
    (
        177,
        '\tif ne, ok := err.(net.Error); ok && ne.Timeout() {\n\t\t// correct: still open, no lines\n\t} else {\n\t\tt.Fatalf("quiet stats connection must stay OPEN (timeout expected), got close error %v", err)\n'
        ,
        (
            '}\n\nfunc TestTCPUploadStatsQuietClosesAtQuarterDuration(t *testing.T) {\n\t// Deterministic 7-point reference evidence (2026-12-19): close at\n\t// dur/4 (dur 2000\u2192500 ms, 8000\u21922000 ms, \xd73 reps each). Two '
            'scaled\n\t// durations prove the dur/4 timing, with tolerant windows to stay\n\t// flake-free under CI load while still excluding "no close" and\n\t// "close at dur" misreadings.\n\tgot, lines := quietStreamC'
            'loseDelay(t, 2000)\n\tif lines != 0 {\n\t\tt.Fatalf("quiet stream must emit NO data lines, got %d", lines)\n'
        )
        ,
    ),
    (
        182,
        ''
        ,
        (
            '\tif got < 300 || got > 1500 {\n\t\tt.Fatalf("dur=2000 quiet close at %dms, want ~500ms (window 300..1500ms)", got)\n\t}\n\tgot2, lines2 := quietStreamCloseDelay(t, 8000)\n\tif lines2 != 0 {\n\t\tt.Fatalf("quiet s'
            'tream must emit NO data lines, got %d", lines2)\n\t}\n\tif got2 < 1200 || got2 > 3200 {\n\t\tt.Fatalf("dur=8000 quiet close at %dms, want ~2000ms (window 1200..3200ms)", got2)\n\t}\n\tif got2 <= got {\n\t\tt.Fatalf'
            '("close must scale with dur (dur/4): %dms then %dms", got, got2)\n\t}\n}\n\nfunc TestTCPUploadStatsLateBytesDoNotCancelIdleGrace(t *testing.T) {\n\t// Reference evidence R1 (2026-12-19): an UPLOAD command ar'
            'riving\n\t// during the quiet grace (t < dur/4) is DISCARDED and does NOT\n\t// cancel the dur/4 close \u2014 the grace decision is made at stream\n\t// start, and in-stream commands never attribute bytes.\n\tport'
            ', _, stop := serveOne(t, nil)\n\tdefer stop()\n\tuuid := "88888888-9999-4aaa-8bbb-555555555555"\n\tc := dialTo(t, port)\n\tdefer c.Close()\n\tc.SetDeadline(time.Now().Add(6 * time.Second))\n\tif got := roundTrip('
            't, c, "HI "+uuid+"\\n"); !strings.HasPrefix(got, "HELLO ") {\n\t\tt.Fatalf("HI -> %q", got)\n\t}\n\tif _, err := c.Write([]byte("UPLOAD_STATS 2000 100 0\\n")); err != nil {\n\t\tt.Fatal(err)\n\t}\n\tbr := bufio.NewRe'
            'ader(c)\n\tack, err := br.ReadString(\'\\n\')\n\tif err != nil || strings.TrimSpace(ack) != `{"t":"u"}` {\n\t\tt.Fatalf("expected the ack line, got %q err %v", ack, err)\n\t}\n\t// The UPLOAD command arrives AFTER '
            'the stream started (t\u22480ms, well\n\t// before the 500 ms grace). Per the corrected reference semantics it\n\t// is DISCARDED (no attribution, no reply), so the quiet stream emits\n\t// NO lines and the grace'
            ' STILL closes the connection at dur/4.\n\tif _, err := c.Write([]byte("UPLOAD 100000\\n" + strings.Repeat("X", 100000-15))); err != nil {\n\t\tt.Fatal(err)\n\t}\n\tstart := time.Now()\n\tc.SetReadDeadline(start.A'
            'dd(4 * time.Second))\n\tlines := 0\n\tfor {\n\t\tline, err := br.ReadString(\'\\n\')\n\t\tif err == nil {\n\t\t\tif strings.TrimSpace(line) != "" {\n\t\t\t\tlines++\n\t\t\t}\n\t\t\tcontinue\n\t\t}\n\t\tif ne, ok := err.(net.Error); ok &'
            '& ne.Timeout() {\n\t\t\tt.Fatal("quiet stream not closed within 4s (grace must fire at dur/4 despite the discarded UPLOAD)")\n\t\t}\n\t\tif lines != 0 {\n\t\t\tt.Fatalf("the discarded UPLOAD must not attribute byte'
            's, got %d data lines", lines)\n\t\t}\n\t\tgot := time.Since(start).Milliseconds()\n\t\tif got > 1500 {\n\t\t\tt.Fatalf("close at %dms is too late for the dur/4 grace (want ~500ms)", got)\n\t\t}\n\t\treturn\n\t}\n}\n\nfunc Te'
            'stTCPUploadStatsQuietTerminalReasonIdleGrace(t *testing.T) {\n\t// The clean dur/4 close emits the upload_stats_done terminal with\n\t// reason "idle-grace" (diagnostic event; V27 \xa74.3 observation).\n\tmetr'
            'ics := filepath.Join(t.TempDir(), "m.jsonl")\n\tsink, err := NewJSONLSink(metrics, 64<<20)\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\tdefer sink.Close()\n\tport, _, stop := serveOne(t, func(c *Config) { c.Metric'
            'sSink = sink })\n\tdefer stop()\n\tc := dialTo(t, port)\n\tdefer c.Close()\n\tc.SetDeadline(time.Now().Add(6 * time.Second))\n\tif got := roundTrip(t, c, "HI 99999999-aaaa-4bbb-8ccc-555555555555\\n"); !strings.H'
            'asPrefix(got, "HELLO ") {\n\t\tt.Fatalf("HI -> %q", got)\n\t}\n\tif _, err := c.Write([]byte("UPLOAD_STATS 800 100 0\\n")); err != nil {\n\t\tt.Fatal(err)\n\t}\n\tbr := bufio.NewReader(c)\n\tack, err := br.ReadString('
            '\'\\n\')\n\tif err != nil || strings.TrimSpace(ack) != `{"t":"u"}` {\n\t\tt.Fatalf("expected ack only, got %q err %v", ack, err)\n\t}\n\tc.SetReadDeadline(time.Now().Add(3 * time.Second))\n\tif _, err := br.ReadStr'
            'ing(\'\\n\'); err == nil {\n\t\tt.Fatal("quiet stream must close at dur/4, got a data line")\n\t} else if ne, ok := err.(net.Error); ok && ne.Timeout() {\n\t\tt.Fatal("quiet stream not closed within 3s")\n\t}\n\tdea'
            'dline := time.Now().Add(3 * time.Second)\n\tfor time.Now().Before(deadline) {\n\t\tif ts := collectStatsTerminals(t, metrics); len(ts) > 0 {\n\t\t\tif r, _ := ts[len(ts)-1]["reason"].(string); r == "idle-grace'
            '" {\n\t\t\t\treturn\n\t\t\t}\n\t\t\tt.Fatalf("terminal reason = %v, want idle-grace", ts[len(ts)-1]["reason"])\n\t\t}\n\t\ttime.Sleep(50 * time.Millisecond)\n\t}\n\tt.Fatal("no upload_stats_done terminal observed after the '
            'idle-grace close")\n'
        )
        ,
    ),
    (
        327,
        (
            'func TestTCPUploadStatsCommandDuringStreamCloses(t *testing.T) {\n\t// REVERIFIED: any other command during an active stream closes the\n\t// connection cleanly. Attribute bytes, start UPLOAD_STATS, read '
            'ack +\n\t// first line, then send "PING 1\\n": the next read must be a CLEAN EOF\n\t// (io.EOF \u2014 not a timeout).\n'
        )
        ,
        (
            'func TestTCPUploadStatsCommandDuringStreamIgnored(t *testing.T) {\n\t// CORRECTED differential (re-run 2026-12-19, pinned 2.11.5.2): a\n\t// command arriving while a TCP-lane stats stream is active is\n\t//'
            ' consumed and DISCARDED silently \u2014 no reply, no close, no\n\t// replacement. The V25 close-on-command claim came from the F-case\n\t// ambiguity (the dur/4 grace firing at 1.0s coincided with the\n\t// UPLO'
            'AD arrival on a dur=4000 quiet stream).\n'
        )
        ,
    ),
    (
        337,
        '\tc.SetDeadline(time.Now().Add(6 * time.Second))\n'
        ,
        '\tc.SetDeadline(time.Now().Add(8 * time.Second))\n'
        ,
    ),
    (
        358,
        '\t// any other command now closes the connection cleanly (EOF)\n'
        ,
        '\t// PING during the active stream: NO reply may come back for it and\n\t// the connection must NOT close \u2014 the stream keeps emitting lines.\n'
        ,
    ),
    (
        362,
        '\t// drain any in-flight stats lines, then the read must end in io.EOF\n\t// (a clean FIN) \u2014 never a timeout and never an RST.\n\tc.SetReadDeadline(time.Now().Add(3 * time.Second))\n\tvar final error\n'
        ,
        '\tc.SetReadDeadline(time.Now().Add(1500 * time.Millisecond))\n\tgotLines := 0\n\tsawPingReply := false\n'
        ,
    ),
    (
        367,
        "\t\tvar line string\n\t\tline, final = br.ReadString('\\n')\n\t\tif final != nil {\n\t\t\tbreak\n"
        ,
        (
            "\t\tline, err := br.ReadString('\\n')\n\t\tif err != nil {\n\t\t\tif ne, ok := err.(net.Error); ok && ne.Timeout() {\n\t\t\t\t// expected end of the observation window WITH the\n\t\t\t\t// connection still open\n\t\t\t\tbreak"
            '\n\t\t\t}\n\t\t\tt.Fatalf("connection must NOT close on an in-stream command, got %v", err)\n'
        )
        ,
    ),
    (
        372,
        '\t\t_ = line // in-flight stats line before the server processed PING\n'
        ,
        '\t\tgotLines++\n\t\tif !strings.Contains(line, "\\"t\\":\\"u\\"") {\n\t\t\tsawPingReply = true\n\t\t}\n'
        ,
    ),
    (
        374,
        '\tif final == nil || final == io.EOF {\n\t\t// clean EOF \u2014 the pinned-reference close\n\t} else {\n\t\tt.Fatalf("command during an active stream must close CLEANLY (io.EOF), got %v", final)\n'
        ,
        (
            '\tif sawPingReply {\n\t\tt.Fatal("the in-stream PING must be discarded with NO reply")\n\t}\n\tif gotLines < 3 {\n\t\tt.Fatalf("the stream must keep emitting lines after the discarded command, got %d", gotLines)'
            '\n'
        )
        ,
    ),
]



def die(msg):
    print("RESTORE-FAIL:", msg)
    body = json.dumps({
        "title": "zz-restore-v31b FAILED",
        "body": "```\n" + msg + "\n```\nNo push was made; main is untouched.",
    }).encode()
    req = urllib.request.Request(
        "https://api.github.com/repos/smahud/SpeedtestServerSwarm/issues",
        data=body, method="POST",
        headers={
            "Authorization": "Bearer " + os.environ.get("GITHUB_TOKEN", ""),
            "Accept": "application/vnd.github+json",
            "Content-Type": "application/json",
        })
    try:
        urllib.request.urlopen(req)
    except Exception as e:
        print("issue-report failed:", e)
    sys.exit(1)


def apply_ops(R, ops):
    lines = R.splitlines(keepends=True)
    for start, old, new in sorted(ops, key=lambda o: -o[0]):
        n = len(old.splitlines(keepends=True)) if old else 0
        cur = "".join(lines[start:start + n]) if n else ""
        if cur != old:
            raise RuntimeError(
                "position verify failed @%d: %r != %r"
                % (start, cur[:60], old[:60]))
        lines[start:start + n] = new.splitlines(keepends=True)
    return "".join(lines)


changed = 0
for path in FILES:
    cur = open(path, encoding="utf-8").read()
    cur_sha = hashlib.sha256(cur.encode("utf-8")).hexdigest()
    if cur_sha == EXPECTED[path]:
        print("ALREADY-OK", path)
        continue
    try:
        got = apply_ops(cur, OPS[path])
    except Exception as e:
        die("patch %s: %s" % (path, e))
    actual = hashlib.sha256(got.encode("utf-8")).hexdigest()
    if actual != EXPECTED[path]:
        die("sha256 mismatch %s: got %s want %s"
            % (path, actual, EXPECTED[path]))
    open(path, "w", encoding="utf-8").write(got)
    changed += 1
    print("RESTORED", path)
if changed == 0:
    print("NOTHING-TO-DO")
    sys.exit(0)
print("RESTORE-OK")
