#!/usr/bin/env bash
set -e

BACKUP_DIR="${BACKUP_DIR:-/var/backups/dunia-snack}"
POSTGRES_CONTAINER="${POSTGRES_CONTAINER:-dunia_snack_postgres}"
POSTGRES_USER="${POSTGRES_USER:-dunia}"
POSTGRES_DB="${POSTGRES_DB:-dunia_snack_db}"
TIMESTAMP=$(date +"%Y%m%d_%H%M%S")
BACKUP_FILE="${BACKUP_DIR}/dunia_snack_backup_${TIMESTAMP}.sql.gz"

mkdir -p "$BACKUP_DIR"

echo "📦 Creating compressed PostgreSQL backup to ${BACKUP_FILE}..."
docker exec -t "$POSTGRES_CONTAINER" pg_dump -U "$POSTGRES_USER" "$POSTGRES_DB" | gzip > "$BACKUP_FILE"

echo "✅ Backup completed: $(ls -lh "$BACKUP_FILE" | awk '{print $5, $9}')"

# Keep last 14 days of backups
echo "🧹 Removing backups older than 14 days..."
find "$BACKUP_DIR" -name "dunia_snack_backup_*.sql.gz" -mtime +14 -delete
echo "✨ Backup retention maintenance finished."
