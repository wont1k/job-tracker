-- +goose Up
CREATE TABLE applications (
                              id SERIAL PRIMARY KEY,
                              company VARCHAR(255) NOT NULL,
                              position VARCHAR(255) NOT NULL,
                              vacancy VARCHAR(255) NOT NULL,
                              vacancy_url TEXT NOT NULL DEFAULT '',
                              salary_min INTEGER,
                              salary_max INTEGER,
                              status VARCHAR(25) NOT NULL DEFAULT 'applied',
                              created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                              updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

                              CHECK (salary_min >= 0),
                              CHECK (salary_max >= 0),
                              CHECK (salary_min <= salary_max),
                              CHECK (status IN ('applied', 'screening', 'technical', 'final', 'offer', 'rejected'))
);

-- +goose Down
DROP TABLE applications;