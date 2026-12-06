DROP TABLE IF EXISTS product_platforms;
DROP TABLE IF EXISTS product_regions;
ALTER TABLE products DROP CONSTRAINT IF EXISTS products_type_check;
ALTER TABLE products DROP COLUMN IF EXISTS type;
DROP TABLE IF EXISTS platforms;
DROP TABLE IF EXISTS regions;
