-- Archive metadata. Bytes live in media. Hidden until object.committed.
CREATE TABLE documents (
    id uuid PRIMARY KEY,
    apartment_id uuid NOT NULL,
    title text NOT NULL,
    type text NOT NULL,
    visibility text NOT NULL,
    expires_on date,
    author_user_id uuid NOT NULL,
    author_role text NOT NULL,
    tenant_generation integer NOT NULL,
    object_id uuid NOT NULL UNIQUE,
    status text NOT NULL,
    deleted boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT documents_title CHECK (char_length(title) BETWEEN 1 AND 200),
    CONSTRAINT documents_type CHECK (type IN ('contract', 'receipt', 'warranty', 'manual')),
    CONSTRAINT documents_visibility CHECK (visibility IN ('both_sides', 'own_side')),
    CONSTRAINT documents_author_role CHECK (author_role IN ('landlord', 'tenant', 'resident')),
    CONSTRAINT documents_generation CHECK (tenant_generation >= 1),
    CONSTRAINT documents_status CHECK (status IN ('awaiting_upload', 'available'))
);

CREATE INDEX documents_apartment_id_idx ON documents (apartment_id) WHERE deleted = false;
