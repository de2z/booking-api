-- +goose Up
CREATE TABLE "public"."reservations" (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    product_id BIGINT NOT NULL REFERENCES "public"."products"(id),
    customer_name TEXT NOT NULL,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'picked_up', 'cancelled', 'expired')),
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW() 
);

CREATE INDEX reservations_pending_expires_idx ON reservations (expires_at) WHERE status = 'pending';

-- +goose Down
DROP TABLE IF EXISTS "public"."reservations";
