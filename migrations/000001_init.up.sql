CREATE TYPE parsing_status AS ENUM (
    'None',
    'Running',
    'Finished'
);
CREATE TABLE IF NOT EXISTS parsings (
    id SERIAL PRIMARY KEY,
    status parsing_status NOT NULL DEFAULT 'None',
    url TEXT NOT NULL,
    category VARCHAR(200) NOT NULL ,
    start_date TIMESTAMP WITH TIME ZONE NOT NULL,
    end_date TIMESTAMP WITH TIME ZONE
);
CREATE TABLE IF NOT EXISTS products (
    id SERIAL PRIMARY KEY,
    parsing_id INTEGER NOT NULL REFERENCES parsings(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    price INTEGER NOT NULL CHECK (price >= 0), -- копейки
    brand VARCHAR(200) NOT NULL,
    category VARCHAR(200) NOT NULL,
    sku VARCHAR(200),
    url TEXT NOT NULL
);
CREATE INDEX ind_products_parsing_id ON products(parsing_id);