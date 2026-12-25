-- The blog post that tells how a project was made. It follows a renamed post,
-- and is cleared when the post is deleted.
ALTER TABLE profile.projects
    ADD COLUMN story VARCHAR(100) REFERENCES blog.posts (slug) ON UPDATE CASCADE ON DELETE SET NULL;
