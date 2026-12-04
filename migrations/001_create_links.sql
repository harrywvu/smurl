CREATE TABLE IF NOT EXISTS links (
    code TEXT PRIMARY KEY,
    original_url text NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);