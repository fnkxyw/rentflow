-- +goose Up
CREATE TABLE notifications (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id uuid NOT NULL,
  title varchar NOT NULL,
  body text,
  type varchar NOT NULL,
  is_read bool DEFAULT false,
  created_at timestamp DEFAULT now()
);

-- +goose Down
DROP TABLE notifications;
