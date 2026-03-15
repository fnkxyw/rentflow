-- +goose Up
CREATE TABLE payments (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  lease_id uuid NOT NULL,
  amount decimal NOT NULL,
  type varchar NOT NULL,
  status varchar NOT NULL DEFAULT 'pending',
  due_date date NOT NULL,
  paid_at timestamp,
  provider_id varchar,
  created_at timestamp DEFAULT now()
);

-- +goose Down
DROP TABLE payments;
