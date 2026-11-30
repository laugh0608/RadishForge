CREATE SCHEMA radishforge;

CREATE TABLE radishforge.schema_migrations (
    version text COLLATE "C" PRIMARY KEY,
    sha256 text NOT NULL CHECK (sha256 ~ '^[0-9a-f]{64}$'),
    applied_at timestamptz NOT NULL DEFAULT statement_timestamp()
);
