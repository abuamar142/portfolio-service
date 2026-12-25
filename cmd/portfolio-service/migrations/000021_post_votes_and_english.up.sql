-- en holds the English title, excerpt and body, like the en columns of the
-- profile. helpful and unhelpful are plain totals: nothing says who voted.
ALTER TABLE blog.posts
    ADD COLUMN en        JSONB   NOT NULL DEFAULT '{}',
    ADD COLUMN helpful   INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN unhelpful INTEGER NOT NULL DEFAULT 0;
