DROP TABLE IF EXISTS event_responses;
DROP TABLE IF EXISTS events;
DROP TABLE IF EXISTS close_friends;

-- Recreate posts without is_close_friends
PRAGMA foreign_keys = OFF;

CREATE TABLE posts_temp (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    author_id INTEGER NOT NULL,
    content TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (author_id) REFERENCES users(id)
);

INSERT INTO posts_temp (id, author_id, content, created_at)
SELECT id, author_id, content, created_at
FROM posts;

DROP TABLE posts;

ALTER TABLE posts_temp RENAME TO posts;

PRAGMA foreign_keys = ON;
