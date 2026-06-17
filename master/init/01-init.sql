CREATE ROLE replica WITH REPLICATION LOGIN PASSWORD 'replicapass';

SELECT pg_create_physical_replication_slot('replica_1');
SELECT pg_create_physical_replication_slot('replica_2');

CREATE DATABASE appdb;

\c appdb;

CREATE TABLE IF NOT EXISTS items (
    id          BIGSERIAL PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    description TEXT,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE ROLE appuser WITH LOGIN PASSWORD 'apppass';
GRANT CONNECT ON DATABASE appdb TO appuser;
GRANT USAGE ON SCHEMA public TO appuser;
GRANT SELECT, INSERT ON items TO appuser;
GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO appuser;
