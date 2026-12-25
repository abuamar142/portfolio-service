-- Blog posts, written in the dashboard instead of as files in the site's repo.
-- A post is public once it is published and its date has come, so a future date
-- schedules it.

CREATE SCHEMA IF NOT EXISTS blog;

CREATE TABLE blog.posts (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug       VARCHAR(100) NOT NULL UNIQUE,
    title      VARCHAR(200) NOT NULL,
    excerpt    VARCHAR(500) NOT NULL DEFAULT '',
    body       TEXT         NOT NULL, -- Markdown
    tags       TEXT[]       NOT NULL DEFAULT '{}',
    date       DATE         NOT NULL,
    published  BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
