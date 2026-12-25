-- Documents and receipts reuse objects. Reading photos still reject PDF.
ALTER TABLE objects DROP CONSTRAINT objects_purpose;
ALTER TABLE objects DROP CONSTRAINT objects_content_type;
ALTER TABLE objects
    ADD CONSTRAINT objects_purpose CHECK (purpose IN ('reading_photo', 'payment_receipt', 'document')),
    ADD CONSTRAINT objects_content_type CHECK (content_type IN ('image/jpeg', 'image/png', 'application/pdf')),
    ADD CONSTRAINT objects_photo_type CHECK (
        purpose <> 'reading_photo' OR content_type IN ('image/jpeg', 'image/png')
    );
