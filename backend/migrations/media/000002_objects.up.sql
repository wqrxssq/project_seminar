-- Reserved and committed objects. Bytes live in S3; this table keeps the check result.
CREATE TABLE objects (
    id uuid PRIMARY KEY,
    apartment_id uuid NOT NULL,
    purpose text NOT NULL,
    object_key text NOT NULL UNIQUE,
    content_type text NOT NULL,
    declared_size bigint NOT NULL,
    actual_size bigint,
    sha256 text,
    status text NOT NULL,
    reject_reason text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT objects_purpose CHECK (purpose IN ('reading_photo')),
    CONSTRAINT objects_status CHECK (status IN ('reserved', 'committed', 'rejected')),
    CONSTRAINT objects_declared_size CHECK (declared_size BETWEEN 1 AND 20971520),
    CONSTRAINT objects_content_type CHECK (content_type IN ('image/jpeg', 'image/png'))
);

CREATE INDEX objects_apartment_id_idx ON objects (apartment_id);
