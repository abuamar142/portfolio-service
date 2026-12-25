-- A hidden project keeps its row and text but leaves the site and the CV data.
ALTER TABLE profile.projects ADD COLUMN hidden BOOLEAN NOT NULL DEFAULT false;
