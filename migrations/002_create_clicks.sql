CREATE TABLE IF NOT EXISTS clicks (
    id         BIGSERIAL PRIMARY KEY,
    short_code VARCHAR(50)  NOT NULL REFERENCES urls (short_code) ON DELETE CASCADE,
    clicked_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    user_agent TEXT,
    ip         VARCHAR(45)
);

CREATE INDEX IF NOT EXISTS idx_clicks_short_code ON clicks (short_code);
CREATE INDEX IF NOT EXISTS idx_clicks_clicked_at  ON clicks (clicked_at);
