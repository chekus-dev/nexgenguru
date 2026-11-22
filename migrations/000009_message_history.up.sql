ALTER TABLE admin_edit_revisions
    DROP CONSTRAINT IF EXISTS admin_edit_revisions_entity_type_check;

ALTER TABLE admin_edit_revisions
    ADD CONSTRAINT admin_edit_revisions_entity_type_check
    CHECK (entity_type IN ('site', 'testimonial', 'application', 'subscriber', 'message'));
