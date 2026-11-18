#!/usr/bin/env bash
set -e

echo "🚀 [Init-DB] Applying database migrations for Dunia Snack ERP..."
for sql_file in /docker-entrypoint-initdb.d/migrations/*.up.sql; do
    if [ -f "$sql_file" ]; then
        echo " -> Executing: $(basename "$sql_file")"
        psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" -f "$sql_file"
    fi
done
echo "✅ [Init-DB] Database schema and initial seeds initialized successfully!"
