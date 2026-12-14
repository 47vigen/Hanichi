-- +goose Up
ALTER TABLE users DROP CONSTRAINT users_avatar_key_check;
ALTER TABLE users ADD CONSTRAINT users_avatar_key_check
    CHECK (avatar_key ~ '^avatar-(0[1-9]|10)$' OR avatar_key = 'avatar-creator');

-- +goose Down
UPDATE users SET avatar_key = NULL WHERE avatar_key = 'avatar-creator';
ALTER TABLE users DROP CONSTRAINT users_avatar_key_check;
ALTER TABLE users ADD CONSTRAINT users_avatar_key_check CHECK (avatar_key ~ '^avatar-(0[1-9]|10)$');
