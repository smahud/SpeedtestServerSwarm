# NetGauge byte-level fixtures (sanitized, upstream-verified + Go-port re-verified)

## TCP (all end with \n; \r stripped per spec before dispatch)
| send | expect |
|---|---|
| `HI` | `HELLO 2.11 (2.11.5) 2026-06-04.1737.7d0993d` |
| `HI <uuid36>` | `HELLO 2.11 (2.11.5) 2026-06-04.1737.7d0993d` |
| `GETIP` | `YOURIP <peer-ip>` |
| `CAPABILITIES` | `CAPABILITIES SERVER_HOST_AUTH UPLOAD_STATS` |
| `SERVERID` | `SERVERID <lowercase-uuid>` |
| `UPTIME` | `UPTIME <seconds>` |
| `PING <x>` | `PONG <epoch-ms>` |
| `INITPLOSS` | `OK` |
| `PLOSS` | `PLOSS <count> <dupes> <maxseq>` |
| `UPLOAD_STATS` | `ERROR` |
| `DOWNLOAD 0` | `\n` |
| `DOWNLOAD 5` | `DOWN\n` |
| `DOWNLOAD 9` | `DOWNLOAD\n` |
| `UPLOAD 20\n` + 10 bytes | `OK 20 <epoch-ms>` |
| `UPLOAD 0` | `ERROR` |
| `QUIT` | close |
| `<binary>` | `ERROR` |

## UDP (datagrams)
| send | expect |
|---|---|
| `LOSS 111 7 <uuid> 222\n` | `RECV 7 222 [1 7 0]\n` |
| `LOSS 111 7 <uuid>\n` | no reply |
