CREATE TABLE staff_sessions (
    token_hash bytea PRIMARY KEY CHECK (octet_length(token_hash) = 32),
    employee_id uuid NOT NULL REFERENCES employees(id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL DEFAULT now() + interval '8 hours'
);
CREATE INDEX staff_sessions_expiry ON staff_sessions (expires_at);
