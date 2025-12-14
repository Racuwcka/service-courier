CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE couriers
(
    id         UUID PRIMARY KEY      DEFAULT public.gen_random_uuid(),
    name       VARCHAR(128) NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE courier_orders
(
    id         UUID PRIMARY KEY     DEFAULT public.gen_random_uuid(),
    courier_id UUID        NOT NULL references couriers (id),
    order_id   UUID        NOT NULL,
    status     TEXT        NOT NULL DEFAULT 'created' CHECK (status IN (
        'created',
        'pending',
        'confirmed',
        'cooking',
        'delivering',
        'completed'
    )),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (order_id)
);

CREATE INDEX idx_courier_orders_active
    ON courier_orders (courier_id)
    WHERE status IN ('created','pending','confirmed','cooking','delivering');

CREATE INDEX idx_courier_orders_order_id ON courier_orders (order_id);
CREATE INDEX idx_courier_orders_status ON courier_orders (status);
CREATE INDEX idx_courier_orders_courier_id ON courier_orders (courier_id);

CREATE TABLE waiting_orders (
    order_id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ DEFAULT now()
);