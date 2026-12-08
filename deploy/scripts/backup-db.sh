#!/usr/bin/env bash
set -euo pipefail

BACKUP_DIR="${BACKUP_DIR:-/var/backups/dunia-snack}"
BACKEND_CONTAINER="${BACKEND_CONTAINER:-dunia_snack_backend}"
DB_PATH="${DB_PATH:-/app/data/dunia_snack.db}"
TIMESTAMP="$(date +"%Y%m%d_%H%M%S")"
TMP_IN_CONTAINER="/tmp/dunia_snack_backup_${TIMESTAMP}.db"
BACKUP_FILE="${BACKUP_DIR}/dunia_snack_backup_${TIMESTAMP}.db.gz"

mkdir -p "$BACKUP_DIR"

echo "Creating consistent SQLite VACUUM INTO backup to ${BACKUP_FILE}..."
docker exec "$BACKEND_CONTAINER" sqlite3 "$DB_PATH" "VACUUM INTO '${TMP_IN_CONTAINER}';"
docker cp "${BACKEND_CONTAINER}:${TMP_IN_CONTAINER}" - | gzip > "$BACKUP_FILE"
docker exec "$BACKEND_CONTAINER" rm -f "$TMP_IN_CONTAINER"

echo "Backup completed: $(ls -lh "$BACKUP_FILE" | awk '{print $5, $9}')"

# Keep last 14 days of backups
find "$BACKUP_DIR" -name "dunia_snack_backup_*.db.gz" -mtime +14 -delete
echo "Retention cleanup completed."
