-- Push type switches and one delivery per user, task, local due day, and type (FR-13, NFR-9).
CREATE TABLE preferences (
    user_id uuid PRIMARY KEY,
    readings boolean NOT NULL DEFAULT true,
    payments boolean NOT NULL DEFAULT true,
    maintenance boolean NOT NULL DEFAULT true,
    document_deadlines boolean NOT NULL DEFAULT true
);

CREATE TABLE deliveries (
    user_id uuid NOT NULL,
    task_id uuid NOT NULL,
    local_due_day date NOT NULL,
    type text NOT NULL,
    collapse_id text NOT NULL,
    delivered_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, task_id, local_due_day, type),
    CONSTRAINT deliveries_type CHECK (type IN ('readings', 'payments', 'maintenance', 'document_deadlines')),
    CONSTRAINT deliveries_collapse CHECK (collapse_id <> '')
);
