CREATE TABLE staff_requests (
    id uuid PRIMARY KEY,
    appeal_id uuid NOT NULL REFERENCES appeals(id) ON DELETE CASCADE,
    requester_id uuid NOT NULL REFERENCES employees(id),
    target_id uuid NOT NULL REFERENCES employees(id),
    kind text NOT NULL CHECK(kind IN ('transfer','colleague')),
    status text NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','approved','rejected')),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX staff_requests_pending ON staff_requests(appeal_id,kind) WHERE status='pending';
