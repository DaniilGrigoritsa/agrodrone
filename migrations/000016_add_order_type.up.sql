BEGIN;

CREATE TYPE order_type AS ENUM ('DEFAULT', 'SPLIT');

ALTER TABLE orders
ADD COLUMN order_type order_type NOT NULL;

COMMIT;