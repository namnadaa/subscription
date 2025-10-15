/*
    Database schema for an information system
    online subscription management.
*/

CREATE TABLE IF NOT EXISTS subscriptions (
	id BIGSERIAL PRIMARY KEY,
	service_name TEXT NOT NULL,
	price INTEGER NOT NULL CHECK (price >= 0),
	user_id UUID NOT NULL,
	start_date TIMESTAMP NOT NULL,
    end_date TIMESTAMP NULL,
	created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_subscriptions_user ON subscriptions(user_id);
CREATE INDEX IF NOT EXISTS idx_subscriptions_service ON subscriptions(service_name);
CREATE INDEX IF NOT EXISTS idx_subscriptions_start ON subscriptions(start_date);
CREATE UNIQUE INDEX IF NOT EXISTS idx_unique_subscription ON subscriptions (user_id, service_name)