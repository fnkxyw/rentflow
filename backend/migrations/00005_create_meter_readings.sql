-- +goose Up
CREATE TABLE meter_readings (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  lease_id uuid NOT NULL,
  type varchar NOT NULL,
  value float NOT NULL,
  period date NOT NULL,
  submitted_by uuid NOT NULL,
  created_at timestamp DEFAULT now()
);

-- +goose Down
DROP TABLE meter_readings;
