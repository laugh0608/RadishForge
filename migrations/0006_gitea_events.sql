CREATE TABLE radishforge.event_sources (
    instance_id text PRIMARY KEY,
    origin text NOT NULL,
    repository_id bigint NOT NULL CHECK (repository_id > 0),
    branch text NOT NULL,
    next_reconcile_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    observed_sha text,
    observed_at timestamptz,
    last_checked_at timestamptz,
    last_failure text,
    CHECK ((observed_sha IS NULL) = (observed_at IS NULL)),
    CHECK (observed_sha IS NULL OR observed_sha ~ '^([0-9a-f]{40}|[0-9a-f]{64})$')
);

CREATE TABLE radishforge.event_inbox (
    instance_id text NOT NULL REFERENCES radishforge.event_sources (instance_id),
    delivery_id uuid NOT NULL,
    payload_sha256 bytea NOT NULL CHECK (octet_length(payload_sha256) = 32),
    received_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY (instance_id, delivery_id)
);

CREATE INDEX event_inbox_by_age ON radishforge.event_inbox (instance_id, received_at);

CREATE TABLE radishforge.event_jobs (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    instance_id text NOT NULL REFERENCES radishforge.event_sources (instance_id),
    phase text NOT NULL CHECK (phase IN ('queued', 'running', 'succeeded', 'failed')),
    available_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    finished_at timestamptz,
    lease_until timestamptz,
    claim_version bigint NOT NULL DEFAULT 0 CHECK (claim_version >= 0),
    attempts integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    rescan boolean NOT NULL DEFAULT false,
    last_failure text,
    CHECK ((phase = 'running') = (lease_until IS NOT NULL)),
    CHECK ((phase IN ('succeeded', 'failed')) = (finished_at IS NOT NULL)),
    CHECK (phase = 'running' OR NOT rescan)
);

CREATE UNIQUE INDEX event_jobs_active ON radishforge.event_jobs (instance_id)
    WHERE phase IN ('queued', 'running');
CREATE INDEX event_jobs_history ON radishforge.event_jobs (instance_id, id DESC);
CREATE INDEX event_jobs_by_age ON radishforge.event_jobs (instance_id, finished_at)
    WHERE finished_at IS NOT NULL;
