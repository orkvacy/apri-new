#!/usr/bin/env bash
# Backup harian: dump MySQL `new-apri` + arsip STORAGE_DIR. Simpan 14 hari.
# Kredensial dibaca dari file env (tanpa password di command line).
# Cron contoh:  15 2 * * *  /opt/apri/deploy/backup.sh >> /var/log/apri-backup.log 2>&1
set -euo pipefail
umask 077

ENV_FILE="${APRI_ENV_FILE:-/etc/apri/api.env}"
BACKUP_DIR="${BACKUP_DIR:-/var/backups/apri}"
RETENTION_DAYS="${RETENTION_DAYS:-14}"
DB_NAME="${DB_NAME:-new-apri}"

[ -r "$ENV_FILE" ] || { echo "env file tidak terbaca: $ENV_FILE" >&2; exit 1; }

# Ambil hanya variabel yang dibutuhkan (tidak men-source seluruh file, tidak mencetak nilainya).
get() { grep -E "^$1=" "$ENV_FILE" | tail -n1 | cut -d= -f2-; }
DSN="$(get DATABASE_DSN)"
STORAGE_DIR="$(get STORAGE_DIR)"
[ -n "$DSN" ] && [ -n "$STORAGE_DIR" ] || { echo "DATABASE_DSN/STORAGE_DIR kosong di $ENV_FILE" >&2; exit 1; }

# DSN: user:pass@tcp(host:port)/db?params
CREDS="${DSN%@tcp(*}"
DB_USER="${CREDS%%:*}"
DB_PASS="${CREDS#*:}"
HOSTPORT="${DSN#*@tcp(}"; HOSTPORT="${HOSTPORT%%)*}"
DB_HOST="${HOSTPORT%%:*}"
DB_PORT="${HOSTPORT##*:}"; [ "$DB_PORT" = "$HOSTPORT" ] && DB_PORT=3306

mkdir -p "$BACKUP_DIR"
STAMP="$(date +%Y%m%d-%H%M%S)"
CNF="$(mktemp)"
trap 'rm -f "$CNF"' EXIT
printf '[client]\nuser=%s\npassword=%s\nhost=%s\nport=%s\n' "$DB_USER" "$DB_PASS" "$DB_HOST" "$DB_PORT" > "$CNF"

mysqldump --defaults-extra-file="$CNF" --single-transaction --routines --default-character-set=utf8mb4 "$DB_NAME" \
  | gzip > "$BACKUP_DIR/db-$STAMP.sql.gz"
tar -czf "$BACKUP_DIR/storage-$STAMP.tar.gz" -C "$(dirname "$STORAGE_DIR")" "$(basename "$STORAGE_DIR")"

find "$BACKUP_DIR" -maxdepth 1 -type f \( -name 'db-*.sql.gz' -o -name 'storage-*.tar.gz' \) -mtime +"$RETENTION_DAYS" -delete
echo "backup selesai: $STAMP"
