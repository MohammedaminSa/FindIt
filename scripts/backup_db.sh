#!/usr/bin/env sh
set -eu

BACKUP_DIR="${BACKUP_DIR:-./backups}"
RETENTION_DAYS="${RETENTION_DAYS:-14}"
CONTAINER_NAME="${CONTAINER_NAME:-findit-postgres-prod}"
DB_USER="${DB_USER:-findit_user}"
DB_NAME="${DB_NAME:-findit_db}"

mkdir -p "$BACKUP_DIR"

TIMESTAMP="$(date +"%Y%m%d_%H%M%S")"
BACKUP_FILE="${BACKUP_DIR}/findit_${TIMESTAMP}.sql.gz"

echo "Starting PostgreSQL backup to ${BACKUP_FILE}..."
docker exec "$CONTAINER_NAME" pg_dump -U "$DB_USER" -d "$DB_NAME" --no-owner --clean --if-exists | gzip > "$BACKUP_FILE"

echo "Pruning backups older than ${RETENTION_DAYS} days..."
find "$BACKUP_DIR" -type f -name "findit_*.sql.gz" -mtime +"$RETENTION_DAYS" -delete

echo "Backup completed: ${BACKUP_FILE}"
