CREATE TABLE categories (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name varchar(40) NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE products (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name varchar(100) NOT NULL,
    image_url text NOT NULL,
    price numeric(6, 2) NOT NULL,
    discount double precision,
    buy_count bigint NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT products_price_range CHECK (price >= 0 AND price <= 1000),
    CONSTRAINT products_discount_range CHECK (discount IS NULL OR (discount >= 0 AND discount <= 100)),
    CONSTRAINT products_buy_count_nonnegative CHECK (buy_count >= 0)
);

CREATE INDEX products_name_idx ON products (name);
CREATE INDEX products_price_idx ON products (price);
CREATE INDEX products_buy_count_idx ON products (buy_count DESC);
CREATE INDEX products_discount_idx ON products (discount DESC) WHERE discount IS NOT NULL;

CREATE TABLE product_categories (
    product_id uuid NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    category_id uuid NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
    PRIMARY KEY (product_id, category_id)
);

CREATE INDEX product_categories_category_id_idx ON product_categories (category_id, product_id);
