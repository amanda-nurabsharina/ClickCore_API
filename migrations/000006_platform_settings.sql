-- ============================================================================
-- ClickCore Platform — Migration 000006: Platform Domain & Global Settings
-- ============================================================================

CREATE TABLE IF NOT EXISTS platform_settings (
    key        VARCHAR(80) PRIMARY KEY,
    value      TEXT        NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO platform_settings (key, value)
VALUES ('club_base_domain', 'clickcore.id')
ON CONFLICT (key) DO NOTHING;
