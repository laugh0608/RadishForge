ALTER TABLE radishforge.issue_creations RENAME TO issue_write_requests;

ALTER TABLE radishforge.issue_write_requests RENAME COLUMN issue_number TO result_id;

-- Zero denotes a repository-level Issue creation. Comment requests use the stable upstream Issue ID.
ALTER TABLE radishforge.issue_write_requests
    ADD COLUMN target_issue_id bigint NOT NULL DEFAULT 0 CHECK (target_issue_id >= 0),
    DROP CONSTRAINT issue_creations_pkey,
    ADD PRIMARY KEY (workbench_issuer, workbench_subject, instance_id, repository_id, target_issue_id, request_id);

DROP INDEX radishforge.issue_creations_pending;
DROP INDEX radishforge.issue_creations_latest;

CREATE UNIQUE INDEX issue_write_requests_pending ON radishforge.issue_write_requests
    (workbench_issuer, workbench_subject, instance_id, repository_id, target_issue_id)
    WHERE phase IN ('sending', 'unknown');

CREATE INDEX issue_write_requests_latest ON radishforge.issue_write_requests
    (workbench_issuer, workbench_subject, instance_id, repository_id, target_issue_id, started_at DESC, request_id DESC);
