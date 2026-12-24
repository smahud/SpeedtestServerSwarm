# lab-tools V42 — skrip probe fleet baca-saja (referensi implementasi)

Sesi V42 menjalankan probe baca-saja fleet via MCP uaeg dengan skrip
Python yang tersanitasi (kredensial TIDAK disertakan di repo). Skrip
aslinya berada di lingkungan eksekusi; bentuk kerjanya:

1. `initialize` (JSON-RPC over HTTPS, header `Authorization: Bearer` +
   `Accept: application/json, text/event-stream` + `Mcp-Session-Id`
   untuk streamable-HTTP MCP).
2. `notifications/initialized` (notification, tanpa id).
3. `tools/list` → `shell_exec` (argumen: command, cwd, env,
   timeout_seconds, background).
4. `tools/call shell_exec` dengan baterai baca-saja TETAP:
   `systemctl show/is-active`, `ss -ltnp`, `sha256sum` biner berjalan,
   `cat VERSION/manifest/registry/agent_state/master_locator`,
   `journalctl -n` (tail), `getent hosts`, `curl -o /dev/null -w`
   ke endpoint controller (probe jangkauan), `ps` top, `uptime`.
5. Tidak ada perintah tulis: tidak ada restart, touch, mv, echo>,
   systemctl start/stop, kill — seluruh verifikasi pasif.

Sanitasi: hanya key-name env yang dicetak (`grep -oE '^[A-Z_]+='),
tanpa nilai; tanpa isi .env; tanpa secret MCP; identitas node dipotong
ke 14 karakter pertama.

Catatan: MCP streamable-HTTP UAEG v1.1.6 menjawab `application/json`
(200) untuk initialize/tools; notification menjawab 202. Kesalahan
umum yang dihindari skrip: (a) lupa header Accept SSE-compatible →
HTTP 406; (b) tidak mengirim Mcp-Session-Id → HTTP 400; (c) tidak
unwrap amplop JSON-RPC `result` → hasil kosong.
