CREATE TABLE radishforge.gitea_resource_grants (
    workbench_issuer text NOT NULL,
    workbench_subject text NOT NULL,
    instance_id text NOT NULL,
    client_id text NOT NULL,
    revision bytea NOT NULL CHECK (octet_length(revision) = 32),
    phase text NOT NULL,
    flow_session_hash bytea CHECK (octet_length(flow_session_hash) = 32),
    operation_expires_at timestamptz,
    nonce text,
    code_verifier text,
    key_id text,
    credentials bytea,
    access_expires_at timestamptz,
    PRIMARY KEY (workbench_issuer, workbench_subject, instance_id),
    FOREIGN KEY (workbench_issuer, workbench_subject, instance_id)
        REFERENCES radishforge.identity_bindings (workbench_issuer, workbench_subject, instance_id)
        ON DELETE CASCADE,
    CHECK ((phase IN ('authorizing', 'verifying')) = (flow_session_hash IS NOT NULL)),
    CHECK ((phase IN ('authorizing', 'verifying', 'refreshing')) = (operation_expires_at IS NOT NULL)),
    CHECK ((phase = 'authorizing') = (nonce IS NOT NULL)),
    CHECK ((phase = 'authorizing') = (code_verifier IS NOT NULL)),
    CHECK ((phase = 'active') = (key_id IS NOT NULL)),
    CHECK ((phase = 'active') = (credentials IS NOT NULL)),
    CHECK ((phase = 'active') = (access_expires_at IS NOT NULL)),
    CHECK (phase IN ('authorizing', 'verifying', 'active', 'refreshing', 'stopped', 'reauthorize', 'unknown'))
);
