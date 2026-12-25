-- Visitor statistics as daily totals. No row describes a person: no IP address,
-- no browser, no cookie or id, only how often a page was opened on a day.

CREATE SCHEMA IF NOT EXISTS stats;

CREATE TABLE stats.views (
    day    DATE         NOT NULL,
    path   VARCHAR(200) NOT NULL,
    source VARCHAR(100) NOT NULL DEFAULT '', -- host of the linking site, on arrival
    views  INTEGER      NOT NULL DEFAULT 0,
    PRIMARY KEY (day, path, source)
);

CREATE TABLE stats.visitors (
    day      DATE PRIMARY KEY,
    visitors INTEGER NOT NULL DEFAULT 0
);
