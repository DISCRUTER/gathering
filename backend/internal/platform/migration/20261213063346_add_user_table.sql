-- +goose Up
CREATE TABLE IF NOT EXISTS users (
  id UUID PRIMARY KEY DEFAULT uuidv7(),
  name TEXT NOT NULL,
  email TEXT UNIQUE NOT NULL,
  password VARCHAR(255) NOT NULL,
  role VARCHAR(20) NOT NULL CONSTRAINT user_role CHECK (role IN ('admin', 'user', 'host')),
  updated_on TIMESTAMPTZ DEFAULT now(),
  created_on TIMESTAMPTZ DEFAULT now()
);

-- +goose Down
DROP TABLE users;
