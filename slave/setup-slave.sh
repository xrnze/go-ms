#!/bin/bash
set -e

if [ -z "$(ls -A "$PGDATA" 2>/dev/null)" ]; then
    echo "Waiting for master to be ready..."
    until pg_isready -h db-master -p 5432 -U postgres; do
        sleep 2
    done

    echo "Taking base backup from master..."
    PGPASSWORD=replicapass pg_basebackup \
        -h db-master \
        -p 5432 \
        -U replica \
        -D "$PGDATA" \
        -Fp \
        -Xs \
        -R \
        -S "$REPLICA_SLOT_NAME"

    echo "Standby initialized from master"
fi

exec /usr/local/bin/docker-entrypoint.sh postgres
