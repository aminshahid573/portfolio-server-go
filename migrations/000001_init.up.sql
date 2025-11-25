-- Create posts table
CREATE TABLE posts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    slug TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL,
    excerpt TEXT,
    date TEXT NOT NULL,
    tags TEXT NOT NULL DEFAULT '[]',
    content TEXT NOT NULL,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now')),
    
    CHECK(length(slug) > 0 AND length(slug) <= 255),
    CHECK(length(title) > 0 AND length(title) <= 500),
    CHECK(date(date) IS NOT NULL),
    CHECK(json_valid(tags))
);

-- Create indexes
CREATE INDEX idx_posts_slug ON posts(slug);
CREATE INDEX idx_posts_date ON posts(date DESC);
CREATE INDEX idx_posts_created_at ON posts(created_at DESC);

-- Create trigger to update updated_at
CREATE TRIGGER trigger_posts_updated_at
AFTER UPDATE ON posts
FOR EACH ROW
WHEN NEW.updated_at = OLD.updated_at
BEGIN
    UPDATE posts SET updated_at = datetime('now')
    WHERE id = NEW.id;
END;