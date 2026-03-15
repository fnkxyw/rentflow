-- +goose Up
CREATE TABLE leases (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  property_id uuid NOT NULL,
  tenant_id uuid NOT NULL,
  rent_amount decimal NOT NULL,
  payment_day int NOT NULL,
  start_date date NOT NULL,
  end_date date,
  status varchar NOT NULL DEFAULT 'active',
  created_at timestamp DEFAULT now()
);

-- +goose Down
DROP TABLE leases;
