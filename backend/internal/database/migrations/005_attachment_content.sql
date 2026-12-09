CREATE TABLE attachment_content (
    attachment_id uuid PRIMARY KEY REFERENCES attachments(id) ON DELETE CASCADE,
    content bytea NOT NULL CHECK(octet_length(content) BETWEEN 1 AND 10485760)
);
