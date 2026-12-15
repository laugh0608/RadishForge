CREATE TABLE radishforge.gitea_binding_flows (
    state_hash bytea PRIMARY KEY CHECK (octet_length(state_hash) = 32),
    session_hash bytea NOT NULL REFERENCES radishforge.auth_sessions (session_hash) ON DELETE CASCADE,
    instance_id text NOT NULL,
    issuer text NOT NULL,
    phase text NOT NULL,
    nonce text,
    code_verifier text,
    user_id bigint,
    login text,
    expires_at timestamptz NOT NULL,
    UNIQUE (session_hash, instance_id),
    CHECK (
        (phase IN ('authorizing', 'verifying') AND nonce IS NOT NULL AND code_verifier IS NOT NULL AND user_id IS NULL AND login IS NULL)
        OR (phase = 'review' AND nonce IS NULL AND code_verifier IS NULL AND user_id IS NOT NULL AND user_id > 0 AND login IS NOT NULL)
    )
);

CREATE TABLE radishforge.identity_bindings (
    workbench_issuer text NOT NULL,
    workbench_subject text NOT NULL,
    instance_id text NOT NULL,
    verified_issuer text NOT NULL,
    user_id bigint NOT NULL CHECK (user_id > 0),
    login text NOT NULL,
    bound_at timestamptz NOT NULL DEFAULT statement_timestamp(),
    PRIMARY KEY (workbench_issuer, workbench_subject, instance_id),
    UNIQUE (instance_id, user_id)
);
