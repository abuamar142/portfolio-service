-- Daily news digests are written like posts but have a page of their own.
ALTER TABLE blog.posts
    ADD COLUMN kind VARCHAR(20) NOT NULL DEFAULT 'article' CHECK (kind IN ('article', 'news'));
