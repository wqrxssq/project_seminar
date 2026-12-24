-- Entitlement per user and unique store receipts (FR-18, FR-19).
CREATE TABLE entitlements (
    user_id uuid PRIMARY KEY,
    plan text NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT entitlements_plan CHECK (plan IN ('base', 'premium'))
);

CREATE TABLE store_receipts (
    store text NOT NULL,
    receipt text NOT NULL,
    user_id uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (store, receipt),
    CONSTRAINT store_receipts_store CHECK (store IN ('app_store', 'google_play')),
    CONSTRAINT store_receipts_receipt CHECK (receipt <> '')
);

CREATE INDEX store_receipts_user_id_idx ON store_receipts (user_id);
