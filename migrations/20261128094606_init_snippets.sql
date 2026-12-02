-- +goose Up
CREATE TABLE snippets (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title VARCHAR(100) NOT NULL,
    content TEXT NOT NULL,
    created DATETIME NOT NULL,
    expires DATETIME NOT NULL
);

CREATE INDEX idx_snippets_created ON snippets(created);
CREATE INDEX idx_snippets_title on snippets(title);

-- +goose Down

DROP TABLE snippets;
