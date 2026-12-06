CREATE TABLE orders (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    total_amount numeric(12, 2) NOT NULL,
    status varchar(20) NOT NULL DEFAULT 'Pending',
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT orders_total_amount_nonnegative CHECK (total_amount >= 0),
    CONSTRAINT orders_status_check CHECK (status IN ('Pending', 'Completed', 'Cancelled', 'Failed'))
);

CREATE INDEX orders_user_id_idx ON orders (user_id);
CREATE INDEX orders_status_idx ON orders (status);

CREATE TABLE payments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id uuid NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    status varchar(20) NOT NULL DEFAULT 'Pending',
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT payments_status_check CHECK (status IN ('Pending', 'Succeeded', 'Failed', 'Refunded'))
);

CREATE INDEX payments_order_id_idx ON payments (order_id);

CREATE TABLE order_items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id uuid NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    order_id uuid NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_name varchar(100) NOT NULL,
    unit_price numeric(12, 2) NOT NULL,
    quantity integer NOT NULL,
    CONSTRAINT order_items_unit_price_nonnegative CHECK (unit_price >= 0),
    CONSTRAINT order_items_quantity_positive CHECK (quantity > 0)
);

CREATE INDEX order_items_product_id_idx ON order_items (product_id);
CREATE INDEX order_items_order_id_idx ON order_items (order_id);

CREATE TABLE digital_keys (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id uuid NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    order_item_id uuid REFERENCES order_items(id) ON DELETE SET NULL,
    key text NOT NULL,
    status varchar(20) NOT NULL DEFAULT 'Available',
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT digital_keys_key_unique UNIQUE (key),
    CONSTRAINT digital_keys_status_check CHECK (status IN ('Sold', 'Available'))
);

CREATE INDEX digital_keys_product_status_idx ON digital_keys (product_id, status);
CREATE INDEX digital_keys_order_item_id_idx ON digital_keys (order_item_id);
