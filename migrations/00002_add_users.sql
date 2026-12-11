-- +goose Up
CREATE TABLE users (
                       id SERIAL PRIMARY KEY,
                       name VARCHAR(25),
                       password_hash VARCHAR(255) NOT NULL,
                       email VARCHAR(255) NOT NULL UNIQUE,
                       created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                       updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
ALTER TABLE applications
    ADD COLUMN user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE;

CREATE INDEX idx_applications_user_id ON applications (user_id);

CREATE TABLE stages (
                        id SERIAL PRIMARY KEY,
                        application_id INTEGER NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
                        type VARCHAR(25) NOT NULL,
                        date TIMESTAMPTZ NOT NULL,
                        result VARCHAR(25) NOT NULL DEFAULT 'pending',
                        notes TEXT NOT NULL DEFAULT '',

                        CHECK (type IN ('screening', 'technical', 'final')),
                        CHECK (result IN ('pending', 'passed', 'failed'))
);

CREATE INDEX idx_stages_application_id
    ON stages(application_id);

-- +goose Down
DROP TABLE stages;
ALTER TABLE applications
DROP COLUMN user_id;
DROP TABLE users;