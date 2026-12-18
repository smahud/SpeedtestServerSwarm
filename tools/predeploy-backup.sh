#!/bin/bash
# =============================================================================
# SpeedtestServerSwarm — pre-deploy backup (mandat V28 §6.3 kondisi 1, 3, 4;
# bagian "Rollback dan pengendalian perubahan").
#
# Backup TERENKRIPSI instalasi lama + verifikasi restore. Skrip ini:
#   - TIDAK menghentikan / me-restart / mengubah layanan apa pun (read-only
#     terhadap sumber; penulisan hanya ke direktori output dan /tmp).
#   - TIDAK menghapus apa pun, termasuk duplikat legacy /opt/speedtestserver.
#   - TIDAK mencatat nilai rahasia ke log/laporan: berkas kredensial (.env,
#     kunci privat, members.json) hanya di-hash / diarsipkan terenkripsi.
#
# Cakupan (ditemukan otomatis, gagal-tutup bila tidak ada sumber) — layout
# P0 nyata per 2026-12-18 (verifikasi UAEG di VPS0/VPS1/VPS2):
#   - /opt/speedtestserver      : controller VPS-0 (bin/, .env, properties)
#                                  DAN duplikat legacy 1.6.0-beta.1/1.1.0 di
#                                  VPS-1/VPS-2 (di-ARSIPKAN, tidak dihapus)
#   - /opt/speedtestserver-node : instalasi node kanonik (VPS-1/VPS-2)
#   - /opt/SpeedtestServerSwarm : layout alternatif (bila ada)
#   - /root/data                : .env/properties legacy (bila ada)
#   - /var/lib/speedtestserver, -node, -executor, -node-executor,
#     -migration                : seluruh state swarm + executor + bukti migrasi
#   - /etc/systemd/system/speedtestserver*.service (unit + executor + node)
#   - /etc/letsencrypt          : sertifikat + kunci + konfigurasi renewal
#   - snapshot DB UAEG opsional via `uaeg db backup`
#
# Hasil di /root/backups/SpeedtestServerSwarm/predeploy-<UTC>/:
#   <host>-speedtestserverswarm-<ts>.tar.gz.enc, backup.key (0600),
#   MANIFEST-on-disk.sha256, MANIFEST-restored.sha256, ARCHIVE_CONTENTS.txt,
#   PREFLIGHT.txt, SHA256SUMS, BACKUP_README.txt, VERIFY.txt
#
# Pemakaian: sudo bash tools/predeploy-backup.sh [--dry-run] [--out DIR]
#   [--skip-letsencrypt] [--skip-uaeg-db] [--keep-temp]
# Uji lokal: STS_PREFIX, STS_PREFIX_NODE, STS_PREFIX_LEGACY, STS_DATA,
#   STS_VARLIB, STS_VARLIB_NODE, STS_VARLIB_EXEC, STS_VARLIB_NODE_EXEC,
#   STS_VARLIB_MIG, STS_UNIT_DIR, STS_LETSENCRYPT, STS_BACKUP_OUT,
#   STS_UAEG_BIN, STS_ALLOW_NON_ROOT=1, STS_TMP (default /tmp).
#   STS_TMP: direktori kerja sementara verifikasi (dekripsi + ekstraksi ganda
#   butuh ~3-4x ukuran sumber) — gunakan STS_TMP=/var/tmp bila /tmp adalah
#   tmpfs kecil (contoh nyata: VPS-1 /tmp 451 MB vs sumber 326 MB → gagal).
#
# Keluar: 0 sukses; 2 kesalahan penggunaan; 4 tidak ada sumber; 5 kegagalan.
# =============================================================================
set -euo pipefail
umask 077

PREFIX_NEW="${STS_PREFIX:-/opt/SpeedtestServerSwarm}"
PREFIX_NODE="${STS_PREFIX_NODE:-/opt/speedtestserver-node}"
PREFIX_LEGACY="${STS_PREFIX_LEGACY:-/opt/speedtestserver}"
DATADIR="${STS_DATA:-/root/data}"
VARLIB="${STS_VARLIB:-/var/lib/speedtestserver}"
VARLIB_NODE="${STS_VARLIB_NODE:-/var/lib/speedtestserver-node}"
VARLIB_EXEC="${STS_VARLIB_EXEC:-/var/lib/speedtestserver-executor}"
VARLIB_NODE_EXEC="${STS_VARLIB_NODE_EXEC:-/var/lib/speedtestserver-node-executor}"
VARLIB_MIG="${STS_VARLIB_MIG:-/var/lib/speedtestserver-migration}"
UNIT_DIR="${STS_UNIT_DIR:-/etc/systemd/system}"
LETSENCRYPT_DIR="${STS_LETSENCRYPT:-/etc/letsencrypt}"
OUT_ROOT="${STS_BACKUP_OUT:-/root/backups/SpeedtestServerSwarm}"
UAEG_BIN="${STS_UAEG_BIN:-/usr/local/bin/uaeg}"
ALLOW_NON_ROOT="${STS_ALLOW_NON_ROOT:-0}"

DRY=0; SKIP_LE=0; SKIP_UAEG=0; KEEP_TMP=0
while [ $# -gt 0 ]; do
  case "$1" in
    --dry-run) DRY=1 ;;
    --out) OUT_ROOT="$2"; shift ;;
    --skip-letsencrypt) SKIP_LE=1 ;;
    --skip-uaeg-db) SKIP_UAEG=1 ;;
    --keep-temp) KEEP_TMP=1 ;;
    *) echo "unknown flag: $1" >&2; exit 2 ;;
  esac
  shift
done

log()  { printf '[predeploy-backup] %s\n' "$*" >&2; }
need() { command -v "$1" >/dev/null 2>&1; }

for tool in tar openssl sha256sum find; do
  need "$tool" || { log "ERROR: alat wajib tidak ada: $tool"; exit 5; }
done
if [ "$(id -u)" != 0 ] && [ "$ALLOW_NON_ROOT" != 1 ]; then
  log "ERROR: jalankan sebagai root (sudo), atau STS_ALLOW_NON_ROOT=1 untuk fixture uji"
  exit 2
fi

TS="$(date -u +%Y%m%dT%H%M%SZ)"
LABEL="predeploy-$TS"
OUT_DIR="$OUT_ROOT/$LABEL"
TMP="$(mktemp -d "${STS_TMP:-/tmp}/sts-predeploy-XXXXXX")"
TMPFREE=$(df -h "$(dirname "$TMP")" 2>/dev/null | tail -1 | tr -s ' ' | cut -d' ' -f4)
log "direktori kerja sementara: $TMP (sisa ruang: ${TMPFREE:-?})"
ENC_NAME="$(hostname 2>/dev/null || echo host)-speedtestserverswarm-$TS.tar.gz.enc"

cleanup() { [ "$KEEP_TMP" = 1 ] || rm -rf "$TMP"; }
trap cleanup EXIT

# --- kumpulkan sumber -------------------------------------------------------
PATHS=()
add_path() { [ -e "$1" ] && PATHS+=("$1") || true; }
add_path "$PREFIX_NEW"
add_path "$PREFIX_NODE"
add_path "$PREFIX_LEGACY"
add_path "$DATADIR"
add_path "$VARLIB"
add_path "$VARLIB_NODE"
add_path "$VARLIB_EXEC"
add_path "$VARLIB_NODE_EXEC"
add_path "$VARLIB_MIG"
UNIT_FILES=()
if [ -d "$UNIT_DIR" ]; then
  while IFS= read -r -d '' f; do UNIT_FILES+=("$f"); add_path "$f"; done \
    < <(find "$UNIT_DIR" -maxdepth 1 -name 'speedtestserver*.service' -print0 2>/dev/null)
fi
[ ${#PATHS[@]} -gt 0 ] || { log "ERROR: tidak ada sumber backup — gagal-tutup"; exit 4; }

# snapshot DB UAEG (management plane) — opsional, snapshot online yang aman
UAEG_SNAP=""
if [ "$SKIP_UAEG" = 0 ] && [ -x "$UAEG_BIN" ] && [ "$(id -u)" = 0 ]; then
  if "$UAEG_BIN" db backup --out "$TMP/uaeg-db-snapshot.db" >/dev/null 2>"$TMP/uaeg.err"; then
    UAEG_SNAP="$TMP/uaeg-db-snapshot.db"; PATHS+=("$UAEG_SNAP")
    log "snapshot DB UAEG: OK"
  else
    log "WARN: uaeg db backup gagal (dilewati)"
  fi
fi

# --- preflight (tanpa rahasia) ----------------------------------------------
write_preflight() {
  local pf="$1" f d
  {
    echo "# PREFLIGHT $LABEL (rahasia tidak dicatat; kredensial hanya di-hash)"
    echo "## host"
    hostname 2>/dev/null || true
    uname -a
    grep -m1 PRETTY_NAME /etc/os-release 2>/dev/null || true
    id
    uptime || true
    echo; echo "## jaringan"
    ip -brief addr 2>/dev/null || true
    ip route 2>/dev/null | head -10 || true
    echo; echo "## disk"
    df -h / /opt /root /var 2>/dev/null || df -h
    echo; echo "## unit speedtestserver"
    systemctl list-units 'speedtestserver*' --all --plain --no-pager 2>/dev/null || true
    for f in "${UNIT_FILES[@]:-}"; do
      [ -n "$f" ] || continue
      echo "--- $f"
      systemctl show "$f" -p ActiveState -p SubState -p UnitFileState -p FragmentPath \
        -p ExecMainPID -p ExecMainStartTimestamp --no-pager 2>/dev/null || true
      sha256sum "$f" 2>/dev/null || true
    done
    echo; echo "## listener 8080/5060"
    ss -tlnp 2>/dev/null | grep -E ':(8080|5060)[[:space:]]' || true
    ss -ulnp 2>/dev/null | grep -E ':(8080|5060)[[:space:]]' || true
    echo; echo "## sumber backup (ukuran)"
    for d in "${PATHS[@]}"; do
      echo "--- $d"
      du -sh "$d" 2>/dev/null || true
    done
    echo; echo "## digest berkas kunci konfigurasi/binary"
    find "${PATHS[@]}" -xdev -type f \( -name 'speedtestserver' -o -name '*.service' \
      -o -name '.env' -o -name 'OoklaServer.properties' -o -name 'VERSION' \
      -o -name 'consent.txt' \) -print0 2>/dev/null \
      | xargs -0 -r sha256sum 2>/dev/null || true
    echo; echo "## identitas swarm (NodeID/NetworkID; bukan rahasia)"
    find "$DATADIR" "$VARLIB" "$VARLIB_NODE" "$VARLIB_EXEC" "$VARLIB_NODE_EXEC" \
      "$PREFIX_NEW" "$PREFIX_NODE" "$PREFIX_LEGACY" -maxdepth 3 \
      \( -name 'members.json' -o -name 'consent.txt' -o -name 'master_locator.json' \
      -o -name 'identity.json' \) -type f -print0 2>/dev/null \
      | xargs -0 -r grep -hoE 'n-[0-9a-f]{32}|net-[0-9a-f]{6,16}' 2>/dev/null | sort -u || true
    echo; echo "## sertifikat (subjek + kedaluwarsa)"
    if [ "$SKIP_LE" = 0 ] && [ -d "$LETSENCRYPT_DIR/live" ]; then
      for d in "$LETSENCRYPT_DIR"/live/*/; do
        [ -f "$d/cert.pem" ] || continue
        echo "--- $d"
        openssl x509 -noout -subject -enddate -in "$d/cert.pem" 2>/dev/null || true
      done
    else
      echo "(letsencrypt dilewati/tidak ada)"
    fi
    echo; echo "## journal (20 baris terakhir per unit)"
    for f in "${UNIT_FILES[@]:-}"; do
      [ -n "$f" ] || continue
      echo "--- $(basename "$f")"
      journalctl -u "$(basename "$f")" -n 20 --no-pager 2>/dev/null || true
    done
  } > "$pf" 2>/dev/null || true
}

log "sumber backup (${#PATHS[@]}):"
printf '  %s\n' "${PATHS[@]}" >&2
TOTAL_SZ=$(du -sch "${PATHS[@]}" 2>/dev/null | tail -1 | cut -f1 || true)
log "total sumber (du): ${TOTAL_SZ:-?}"

if [ "$DRY" = 1 ]; then
  log "DRY-RUN: preflight ke $TMP/PREFLIGHT.dry.txt (tidak ada arsip ditulis)"
  write_preflight "$TMP/PREFLIGHT.dry.txt"
  sed -n '1,40p' "$TMP/PREFLIGHT.dry.txt" >&2 || true
  log "DRY-RUN selesai — output akan ditulis ke $OUT_DIR/"
  exit 0
fi

mkdir -p "$OUT_DIR"
chmod 700 "$OUT_DIR"
write_preflight "$OUT_DIR/PREFLIGHT.txt"

# --- manifest on-disk -------------------------------------------------------
find "${PATHS[@]}" -xdev -type f -print0 2>/dev/null | sort -z | xargs -0 -r sha256sum \
  > "$OUT_DIR/MANIFEST-on-disk.sha256" 2>/dev/null || true
PRE_COUNT=$(wc -l < "$OUT_DIR/MANIFEST-on-disk.sha256")
log "manifest on-disk: $PRE_COUNT berkas"

# --- arsip + enkripsi -------------------------------------------------------
INNER="$TMP/$ENC_NAME.inner.tar.gz"
set +e
tar -czf "$INNER" --numeric-owner --warning=no-file-changed "${PATHS[@]}" 2>"$TMP/tar.err"
TAR_RC=$?
set -e
if [ "$TAR_RC" != 0 ] && [ "$TAR_RC" != 1 ]; then
  log "ERROR: tar gagal rc=$TAR_RC"; exit 5
fi
[ "$TAR_RC" = 1 ] && log "WARN: beberapa berkas berubah saat dibaca (rc=1) — diverifikasi"

tar -tzf "$INNER" > "$OUT_DIR/ARCHIVE_CONTENTS.txt" 2>/dev/null
ARC_COUNT=$(wc -l < "$OUT_DIR/ARCHIVE_CONTENTS.txt")

openssl rand -base64 48 > "$OUT_DIR/backup.key"
chmod 600 "$OUT_DIR/backup.key"
ENC="$OUT_DIR/$ENC_NAME"
openssl enc -aes-256-cbc -pbkdf2 -iter 200000 -salt \
  -in "$INNER" -out "$ENC" -pass file:"$OUT_DIR/backup.key" \
  || { log "ERROR: enkripsi gagal"; exit 5; }
chmod 600 "$ENC"
rm -f "$INNER"
ENC_SHA=$(sha256sum "$ENC" | cut -d' ' -f1)
ENC_SZ=$(stat -c '%s' "$ENC")
printf '%s  %s\n' "$ENC_SHA" "$ENC_NAME" > "$OUT_DIR/SHA256SUMS"

# --- verifikasi restore ------------------------------------------------------
VR1="$TMP/verify1"; VR2="$TMP/verify2"
openssl enc -d -aes-256-cbc -pbkdf2 -iter 200000 -in "$ENC" -out "$TMP/verify.tar.gz" \
  -pass file:"$OUT_DIR/backup.key" || { log "ERROR: dekripsi verifikasi gagal"; exit 5; }
mkdir -p "$VR1" "$VR2"
tar -xzf "$TMP/verify.tar.gz" -C "$VR1" 2>/dev/null || { log "ERROR: ekstraksi-1 gagal"; exit 5; }
tar -xzf "$TMP/verify.tar.gz" -C "$VR2" 2>/dev/null || { log "ERROR: ekstraksi-2 gagal"; exit 5; }
(cd "$VR1" && find . -type f -print0 | sort -z | xargs -0 -r sha256sum | sed 's|  \./|  |') \
  > "$OUT_DIR/MANIFEST-restored.sha256"
(cd "$VR2" && find . -type f -print0 | sort -z | xargs -0 -r sha256sum | sed 's|  \./|  |') \
  > "$TMP/verify2.sha256"
if ! diff -q "$OUT_DIR/MANIFEST-restored.sha256" "$TMP/verify2.sha256" >/dev/null; then
  log "ERROR: dua ekstraksi menghasilkan digest berbeda — arsip tidak stabil"; exit 5
fi
POST_COUNT=$(wc -l < "$OUT_DIR/MANIFEST-restored.sha256")
sed 's|  /|  |' "$OUT_DIR/MANIFEST-on-disk.sha256" > "$TMP/on-disk-rel.sha256"
diff "$TMP/on-disk-rel.sha256" "$OUT_DIR/MANIFEST-restored.sha256" > "$TMP/drift.txt" || true
DRIFT=$(grep -c '^[<>]' "$TMP/drift.txt" 2>/dev/null || true)
DRIFT=${DRIFT:-0}
CRIT_DRIFT=0
if [ -s "$TMP/drift.txt" ]; then
  CRIT_DRIFT=$(grep -E '^[<>] [0-9a-f]{64}  .*(speedtestserver$|\.env$|OoklaServer\.properties$|\.service$)' \
    "$TMP/drift.txt" 2>/dev/null | grep -cv 'uaeg-db-snapshot' || true)
  CRIT_DRIFT=${CRIT_DRIFT:-0}
fi

{
  echo "# VERIFY $LABEL"
  echo "dekripsi: OK (aes-256-cbc pbkdf2 iter 200000)"
  echo "ekstraksi ganda: digest identik ($POST_COUNT berkas)"
  echo "berkas on-disk saat manifest: $PRE_COUNT; dalam arsip: $ARC_COUNT; hasil ekstraksi: $POST_COUNT"
  echo "drift on-disk vs arsip: $DRIFT baris diff (berkas hidup seperti metrics.jsonl wajar berbeda)"
  if [ -s "$TMP/drift.txt" ]; then
    echo "--- drift (maks 40 baris):"
    head -40 "$TMP/drift.txt"
  fi
  echo "drift berkas kritis: $CRIT_DRIFT (binary/.env/properties/unit) — harus 0"
  echo "df setelah backup:"
  df -h / "$OUT_ROOT" 2>/dev/null || df -h /
} > "$OUT_DIR/VERIFY.txt" 2>/dev/null

if [ "$CRIT_DRIFT" != 0 ]; then
  log "ERROR: berkas kritis berubah selama backup — ulangi saat host tenang"; exit 5
fi

# --- README restore ----------------------------------------------------------
cat > "$OUT_DIR/BACKUP_README.txt" <<EOF
# Restore pra-deploy — $LABEL (host: $(hostname 2>/dev/null))
Arsip  : $ENC_NAME  (sha256 $ENC_SHA)
Enkripsi: openssl aes-256-cbc, pbkdf2, iter 200000, kunci: backup.key (0600)
Kunci disimpan root-only di direktori ini. SALIN backup.key (dan idealnya
arsip .enc) ke penyimpanan luar host SEBELUM deployment. Tanpa kunci, arsip
tidak dapat dipulihkan.

Restore (contoh; verifikasi dulu, jangan timpa tanpa sengaja):
  openssl enc -d -aes-256-cbc -pbkdf2 -iter 200000 -in "$ENC_NAME" \\
    -pass file:backup.key -out /tmp/restore.tar.gz
  mkdir -p /tmp/restore-root && tar -xzf /tmp/restore.tar.gz -C /tmp/restore-root
  # lalu salin path yang diperlukan, sesuai layout host (mis. node VPS-1/VPS-2):
  #   opt/speedtestserver-node -> /opt/speedtestserver-node
  #   opt/speedtestserver      -> /opt/speedtestserver      (controller VPS-0
  #                               atau duplikat legacy di node — jangan timpa
  #                               instalasi aktif dengan duplikat legacy)
  #   var/lib/speedtestserver* -> /var/lib/… (state, identitas, konsensus)
  #   root/data/OoklaServer.properties -> /root/data/
  #   etc/systemd/system/speedtestserver*.service -> /etc/systemd/system/
  #   etc/letsencrypt/* -> /etc/letsencrypt/ (pertahankan permission kunci 600)
  # setelah restore unit: systemctl daemon-reload && systemctl restart <unit>
Rollback deployment harus memulihkan binary signed known-good + config
kompatibel TANPA meregenerasi identitas (NodeID), signer controller, atau
NetworkID (mandat V28). Verifikasi: VERIFY.txt; manifest: MANIFEST-*.sha256.
EOF

printf 'SUMMARY host=%s label=%s out=%s\n' "$(hostname 2>/dev/null)" "$LABEL" "$OUT_DIR" >&2
printf 'SUMMARY archive=%s bytes=%s sha256=%s\n' "$ENC_NAME" "$ENC_SZ" "$ENC_SHA" >&2
printf 'SUMMARY files_on_disk=%s files_in_archive=%s files_extracted=%s drift_lines=%s critical_drift=%s\n' \
  "$PRE_COUNT" "$ARC_COUNT" "$POST_COUNT" "$DRIFT" "$CRIT_DRIFT" >&2
printf 'SUMMARY verify=OK restore_key=backup.key(0600) copy_key_offhost=REQUIRED\n' >&2
log "selesai — $OUT_DIR"
exit 0
