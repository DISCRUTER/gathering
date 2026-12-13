-- +goose Up
CREATE TABLE IF NOT EXISTS hosts (
  host_id uuid PRIMARY KEY REFERNCES users (user_id) ON DELETE CASCADE,
  contact_email text NOT NULL UNIQUE,
  stripe_id text NOT NULL UNIQUE,
  stripe_onboarding_status varchar(20) NOT NULL CHECK (stripe_onboarding_status IN ('pending', 'completed')),
  approval_status varchar(20) NOT NULL CHECK (approval_status IN ('pending', 'rejected', 'completed')),
  approved_on timestamptz DEFAULT now()
);

-- +goose Down
DROP TABLE hosts;
