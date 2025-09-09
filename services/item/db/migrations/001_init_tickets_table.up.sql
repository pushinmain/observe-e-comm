CREATE TABLE items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    name VARCHAR TEXT,
    description VARCHAR,
    price FLOAT,
    accound_id BIGINT
);