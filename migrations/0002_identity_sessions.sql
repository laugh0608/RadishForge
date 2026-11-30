CREATE TABLE radishforge.oidc_logins (
    state_hash bytea PRIMARY KEY CHECK (octet_length(state_hash) = 32),
    browser_hash bytea NOT NULL CHECK (octet_length(browser_hash) = 32),
    issuer text NOT NULL,
    nonce text NOT NULL,
    code_verifier text NOT NULL,
    expires_at timestamptz NOT NULL
);

CREATE INDEX oidc_logins_expiry ON radishforge.oidc_logins (expires_at);

CREATE TABLE radishforge.auth_sessions (
    session_hash bytea PRIMARY KEY CHECK (octet_length(session_hash) = 32),
    issuer text NOT NULL,
    subject text NOT NULL CHECK (subject <> ''),
    expires_at timestamptz NOT NULL,
    idle_expires_at timestamptz NOT NULL CHECK (idle_expires_at <= expires_at)
);

CREATE INDEX auth_sessions_idle_expiry ON radishforge.auth_sessions (idle_expires_at);
