CREATE TABLE IF NOT EXISTS site_content (
    id         SMALLINT PRIMARY KEY CHECK (id = 1),
    snapshot   JSONB NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE testimonials
    ADD COLUMN IF NOT EXISTS email TEXT NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS admin_edit_revisions (
    id          BIGSERIAL PRIMARY KEY,
    entity_type TEXT NOT NULL CHECK (entity_type IN ('site', 'testimonial')),
    entity_id   TEXT NOT NULL,
    label       TEXT NOT NULL,
    snapshot    JSONB NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS admin_edit_revisions_created_idx
    ON admin_edit_revisions (created_at DESC);
