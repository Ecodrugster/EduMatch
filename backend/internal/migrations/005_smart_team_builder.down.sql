-- Down Migration 005: Rollback Smart Team Builder tables and columns

DROP TABLE IF EXISTS peer_reviews;
DROP TABLE IF EXISTS team_members;
DROP TABLE IF EXISTS invites;
DROP TABLE IF EXISTS role_requirements;
DROP TABLE IF EXISTS project_roles;
DROP TABLE IF EXISTS user_availability;
DROP TABLE IF EXISTS user_skills;
DROP TABLE IF EXISTS skills;

ALTER TABLE users DROP COLUMN IF EXISTS avg_peer_score;
ALTER TABLE projects DROP COLUMN IF EXISTS deadline;
ALTER TABLE projects DROP COLUMN IF EXISTS status;
