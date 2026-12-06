CREATE TABLE promotions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    title varchar(30) NOT NULL,
    subtitle varchar(60) NOT NULL,
    description text NOT NULL,
    additional_description text,
    image_url text NOT NULL,
    discount_code varchar(30),
    discount double precision,
    button_text varchar(20) NOT NULL,
    button_url text NOT NULL,
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT promotions_discount_range CHECK (discount IS NULL OR (discount >= 0 AND discount <= 100)),
    CONSTRAINT promotions_date_range CHECK (ends_at >= starts_at)
);

CREATE INDEX promotions_starts_at_idx ON promotions (starts_at DESC);
CREATE INDEX promotions_ends_at_idx ON promotions (ends_at);
