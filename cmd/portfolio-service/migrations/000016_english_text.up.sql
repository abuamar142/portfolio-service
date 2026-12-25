-- English text for the content that was stored in Indonesian only.
--   `en` holds the translated fields of a row under their JSON names, e.g.
--   {"title": "...", "description": "..."}. A field that is missing there is
--   shown in Indonesian, so a new row works before anyone translates it.

ALTER TABLE profile.personal_info     ADD COLUMN en JSONB NOT NULL DEFAULT '{}';
ALTER TABLE profile.experiences       ADD COLUMN en JSONB NOT NULL DEFAULT '{}';
ALTER TABLE profile.projects          ADD COLUMN en JSONB NOT NULL DEFAULT '{}';
ALTER TABLE profile.education         ADD COLUMN en JSONB NOT NULL DEFAULT '{}';
ALTER TABLE achievements.achievements ADD COLUMN en JSONB NOT NULL DEFAULT '{}';
