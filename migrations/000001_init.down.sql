DROP TRIGGER IF EXISTS trigger_posts_updated_at;
DROP INDEX IF EXISTS idx_posts_created_at;
DROP INDEX IF EXISTS idx_posts_date;
DROP INDEX IF EXISTS idx_posts_slug;
DROP TABLE IF EXISTS posts;