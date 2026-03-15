-- +goose Up
CREATE TABLE properties (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  landlord_id uuid NOT NULL,
  title varchar NOT NULL,
  address varchar NOT NULL,
  area float,
  rooms int,
  floor int,
  total_floors int,
  description text,
  status varchar NOT NULL DEFAULT 'active',
  created_at timestamp DEFAULT now()
);

-- +goose Down
DROP TABLE properties;
