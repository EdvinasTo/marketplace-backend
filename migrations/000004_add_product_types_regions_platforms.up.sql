CREATE TABLE regions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name varchar(50) NOT NULL
);

CREATE TABLE platforms (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name varchar(50) NOT NULL
);

ALTER TABLE products
    ADD COLUMN type varchar(20) NOT NULL DEFAULT 'Game',
    ADD CONSTRAINT products_type_check CHECK (type IN ('Game', 'Software', 'DLC', 'Gift Card'));

ALTER TABLE products ALTER COLUMN type DROP DEFAULT;

CREATE TABLE product_regions (
    product_id uuid NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    region_id uuid NOT NULL REFERENCES regions(id) ON DELETE CASCADE,
    PRIMARY KEY (product_id, region_id)
);

CREATE INDEX product_regions_region_id_idx ON product_regions (region_id, product_id);

CREATE TABLE product_platforms (
    product_id uuid NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    platform_id uuid NOT NULL REFERENCES platforms(id) ON DELETE CASCADE,
    PRIMARY KEY (product_id, platform_id)
);

CREATE INDEX product_platforms_platform_id_idx ON product_platforms (platform_id, product_id);
