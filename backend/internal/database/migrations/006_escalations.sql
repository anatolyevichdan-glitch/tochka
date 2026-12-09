CREATE TABLE escalations (
    appeal_id uuid PRIMARY KEY REFERENCES appeals(id) ON DELETE CASCADE,
    encrypted_contact bytea NOT NULL,
    token_hash bytea UNIQUE CHECK(token_hash IS NULL OR octet_length(token_hash)=32),
    expires_at timestamptz,
    used boolean NOT NULL DEFAULT false
);
