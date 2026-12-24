ALTER TABLE objects DROP CONSTRAINT objects_photo_type;
ALTER TABLE objects DROP CONSTRAINT objects_purpose;
ALTER TABLE objects DROP CONSTRAINT objects_content_type;
ALTER TABLE objects
    ADD CONSTRAINT objects_purpose CHECK (purpose IN ('reading_photo')),
    ADD CONSTRAINT objects_content_type CHECK (content_type IN ('image/jpeg', 'image/png'));
