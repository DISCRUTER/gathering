-- +goose Up
CREATE TABLE IF NOT EXISTS users (
  user_id uuid PRIMARY KEY DEFAULT uuidv7(),
  name text NOT NULL,
  email text UNIQUE NOT NULL,
  password varchar(255) NOT NULL,
  role varchar(20) NOT NULL CONSTRAINT user_role CHECK (role IN ('admin', 'user', 'host')),
  updated_on timestamptz DEFAULT now(),
  created_on timestamptz DEFAULT now(),

  CONSTRAINT check_users_email_normalized CHECK (email = LOWER(TRIM(email)))
);

-- +goose Down
DROP TABLE users;
