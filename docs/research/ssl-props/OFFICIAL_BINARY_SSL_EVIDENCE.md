> **HISTORICAL EVIDENCE — ARCHITECTURE SUPERSEDED 2026-12-09:** This document is retained for the exact date, commit, host and test scope it originally records. It is not current architecture authority or an active execution instruction. Read docs/context/START_HERE.md, CONTRACT.md and docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md. Historical PASS claims do not prove automatic membership, full root-equivalent Controller authority, the shared node-signed Guest bridge or direct physical multi-node DL+UL distribution unless that exact behavior was tested in the recorded environment.

---

# Empirical SSL behavior — official OoklaServer binary (2.11.5.2, linux-x86_64) — 2026-11-28

## Skenario A
Generating self-signed certificate
TLS context initialized using self-signed certificate <4a:33:5b:58:67:7b:c3:63:eb:26:7e:03:ad:81:b0:13:1c:11:53:ce>
Failed to generate LE certificate: Application exception: Invalid response (401) from certificate server: Unauthorized

## Skenario B
Generating self-signed certificate
TLS context initialized using self-signed certificate <58:e5:47:1e:50:29:c8:7a:a8:08:bd:a0:b4:48:82:6f:24:17:54:8b>
Failed to generate LE certificate: Application exception: Invalid response (401) from certificate server: Unauthorized

## Skenario C
Initializing TLS context with provided certificate '/tmp/ook/cert.pem'
Successfully loaded certificate chain with 0 intermediate certificate(s)
Initializing TLS context with provided key '/tmp/ook/key.pem'
TLS context initialized using user-defined certificate <69:8f:fe:ff:4d:e7:c4:19:5c:4b:0f:2c:d6:6b:5c:ca:6a:9c:dc:9e>

## Skenario E
Initializing TLS context with provided certificate '/tmp/ook/cert.pem'
Successfully loaded certificate chain with 0 intermediate certificate(s)
Initializing TLS context with provided key '/tmp/ook/key2.pem'
Failed to initialize TLS context: Invalid argument: Private key does not match certificate public key. Verify the correct key file is configured.
Generating self-signed certificate

## Skenario F
Initializing TLS context with provided certificate '/tmp/ook/cert-TIDAKADA.pem'
Failed to load certificate chain: File access error: Cannot open certificate file: /tmp/ook/cert-TIDAKADA.pem
Failed to initialize TLS context: File access error: Cannot open certificate file: /tmp/ook/cert-TIDAKADA.pem
Generating self-signed certificate
TLS context initialized using self-signed certificate <be:97:c1:f4:94:12:db:5f:78:73:72:06:a7:e9:9a:24:56:cf:31:91>

## Skenario G
Generating self-signed certificate
TLS context initialized using self-signed certificate <ec:60:8a:bd:54:cc:eb:33:cc:1d:0e:37:37:e6:25:8c:bc:8d:ff:4e>
Failed to generate LE certificate: Application exception: Invalid response (401) from certificate server: Unauthorized

## Skenario H

## Skenario I
Initializing TLS context with provided certificate '/tmp/ook/fullchain.pem'
Successfully loaded certificate chain with 1 intermediate certificate(s)
Initializing TLS context with provided key '/tmp/ook/leaf.key'
TLS context initialized using user-defined certificate <66:5f:bb:69:18:e2:3f:b3:54:d8:cd:d4:a3:a1:7b:f0:5a:ad:fb:83>

