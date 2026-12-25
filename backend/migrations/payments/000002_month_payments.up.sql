-- Monthly payment marker. Money is not transferred.
CREATE TABLE payments (
    apartment_id uuid NOT NULL,
    month text NOT NULL,
    status text NOT NULL,
    receipt_object_id uuid,
    confirmed_at timestamptz,
    PRIMARY KEY (apartment_id, month),
    CONSTRAINT payments_month CHECK (month ~ '^[0-9]{4}-(0[1-9]|1[012])$'),
    CONSTRAINT payments_status CHECK (status IN ('open', 'receipt_attached', 'confirmed'))
);

-- Receipt bytes wait here until object.committed.
CREATE TABLE payment_uploads (
    apartment_id uuid NOT NULL,
    month text NOT NULL,
    object_id uuid NOT NULL UNIQUE,
    PRIMARY KEY (apartment_id, month)
);
