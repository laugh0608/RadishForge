ALTER TABLE radishforge.gitea_resource_grants
    ADD COLUMN purpose text NOT NULL DEFAULT 'resource_read'
        CHECK (purpose IN ('resource_read', 'issue_write')),
    DROP CONSTRAINT gitea_resource_grants_pkey,
    ADD PRIMARY KEY (workbench_issuer, workbench_subject, instance_id, purpose),
    ADD UNIQUE (workbench_issuer, workbench_subject, instance_id, client_id);

CREATE TABLE radishforge.issue_creations (
    workbench_issuer text NOT NULL,
    workbench_subject text NOT NULL,
    instance_id text NOT NULL,
    repository_id bigint NOT NULL CHECK (repository_id > 0),
    actor_id bigint NOT NULL CHECK (actor_id > 0),
    request_id uuid NOT NULL,
    payload_sha256 bytea NOT NULL CHECK (octet_length(payload_sha256) = 32),
    phase text NOT NULL CHECK (phase IN ('sending', 'unknown', 'created', 'rejected', 'acknowledged')),
    issue_number bigint CHECK (issue_number > 0),
    started_at timestamptz NOT NULL DEFAULT statement_timestamp(),
    deadline_at timestamptz NOT NULL,
    PRIMARY KEY (workbench_issuer, workbench_subject, instance_id, repository_id, request_id),
    CHECK (phase <> 'created' OR issue_number IS NOT NULL)
);

CREATE UNIQUE INDEX issue_creations_pending ON radishforge.issue_creations
    (workbench_issuer, workbench_subject, instance_id, repository_id)
    WHERE phase IN ('sending', 'unknown');

CREATE INDEX issue_creations_latest ON radishforge.issue_creations
    (workbench_issuer, workbench_subject, instance_id, repository_id, started_at DESC, request_id DESC);
