-- Apartment task projection (FR-11, FR-15). Calendar does not store readings or payments.
CREATE TABLE apartments (
    apartment_id uuid PRIMARY KEY
);

CREATE TABLE meters (
    meter_id uuid PRIMARY KEY,
    apartment_id uuid NOT NULL REFERENCES apartments (apartment_id)
);

CREATE INDEX meters_apartment_id_idx ON meters (apartment_id);

CREATE TABLE committed_readings (
    meter_id uuid NOT NULL REFERENCES meters (meter_id),
    month text NOT NULL,
    PRIMARY KEY (meter_id, month),
    CONSTRAINT committed_readings_month CHECK (month ~ '^[0-9]{4}-(0[1-9]|1[0-2])$')
);

CREATE TABLE settled_payments (
    apartment_id uuid NOT NULL REFERENCES apartments (apartment_id),
    month text NOT NULL,
    PRIMARY KEY (apartment_id, month),
    CONSTRAINT settled_payments_month CHECK (month ~ '^[0-9]{4}-(0[1-9]|1[0-2])$')
);

CREATE TABLE document_facts (
    document_id uuid PRIMARY KEY,
    apartment_id uuid NOT NULL REFERENCES apartments (apartment_id),
    expires_on date,
    visibility text NOT NULL,
    author_user_id uuid NOT NULL,
    author_role text NOT NULL,
    tenant_generation integer NOT NULL,
    deleted boolean NOT NULL DEFAULT false,
    CONSTRAINT document_facts_visibility CHECK (visibility IN ('both_sides', 'own_side')),
    CONSTRAINT document_facts_role CHECK (author_role IN ('landlord', 'tenant', 'resident')),
    CONSTRAINT document_facts_generation CHECK (tenant_generation >= 1)
);

CREATE TABLE tasks (
    id uuid PRIMARY KEY,
    apartment_id uuid NOT NULL REFERENCES apartments (apartment_id),
    kind text NOT NULL,
    status text NOT NULL,
    month text,
    due_on date NOT NULL,
    meter_id uuid,
    document_id uuid,
    title text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT tasks_kind CHECK (kind IN ('reading', 'payment', 'maintenance', 'document')),
    CONSTRAINT tasks_status CHECK (status IN ('open', 'closed')),
    CONSTRAINT tasks_month CHECK (month IS NULL OR month ~ '^[0-9]{4}-(0[1-9]|1[0-2])$'),
    CONSTRAINT tasks_reading_meter CHECK (kind <> 'reading' OR meter_id IS NOT NULL),
    CONSTRAINT tasks_maintenance_title CHECK (kind <> 'maintenance' OR title <> ''),
    CONSTRAINT tasks_document_id CHECK (kind <> 'document' OR document_id IS NOT NULL)
);

CREATE UNIQUE INDEX tasks_reading_month_uidx ON tasks (apartment_id, meter_id, month) WHERE kind = 'reading';
CREATE UNIQUE INDEX tasks_payment_month_uidx ON tasks (apartment_id, month) WHERE kind = 'payment';
CREATE UNIQUE INDEX tasks_document_uidx ON tasks (document_id) WHERE kind = 'document';
CREATE INDEX tasks_apartment_month_idx ON tasks (apartment_id, month);
CREATE INDEX tasks_due_open_idx ON tasks (due_on) WHERE status = 'open';
