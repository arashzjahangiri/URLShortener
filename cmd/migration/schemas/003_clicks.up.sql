-- click tracking table
CREATE TABLE IF NOT EXISTS clicks (
    id          BIGSERIAL PRIMARY KEY,
    url_id      VARCHAR(12) NOT NULL REFERENCES urls(id),
    clicked_at  TIMESTAMP   NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS clicks_url_id_idx ON clicks (url_id);
