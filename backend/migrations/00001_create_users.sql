-- +goose Up
CREATE TABLE users (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  email varchar UNIQUE NOT NULL,
  phone varchar,
  full_name varchar,
  password_hash varchar NOT NULL,
  role varchar NOT NULL,
  created_at timestamp DEFAULT now()
);

-- +goose Down
DROP TABLE users;
