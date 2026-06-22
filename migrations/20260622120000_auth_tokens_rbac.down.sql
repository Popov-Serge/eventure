DROP TABLE IF EXISTS token_blacklist;
DROP TABLE IF EXISTS refresh_tokens;

ALTER TABLE users
    DROP COLUMN IF EXISTS role;
