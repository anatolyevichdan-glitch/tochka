ALTER TABLE messages ADD COLUMN sequence bigint;
WITH ordered AS (
    SELECT id, row_number() OVER (PARTITION BY appeal_id ORDER BY created_at, id) AS sequence
    FROM messages
)
UPDATE messages SET sequence = ordered.sequence FROM ordered WHERE messages.id = ordered.id;
ALTER TABLE messages
    ALTER COLUMN sequence SET NOT NULL,
    ADD CONSTRAINT messages_sequence_positive CHECK (sequence > 0),
    ADD CONSTRAINT messages_sequence_unique UNIQUE (appeal_id, sequence);
ALTER TABLE appeals ADD COLUMN last_message_sequence bigint NOT NULL DEFAULT 0
    CHECK (last_message_sequence >= 0);
UPDATE appeals a SET last_message_sequence = (
    SELECT COALESCE(max(m.sequence), 0) FROM messages m WHERE m.appeal_id = a.id
);
