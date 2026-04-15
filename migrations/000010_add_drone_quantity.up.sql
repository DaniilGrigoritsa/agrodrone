ALTER TABLE drones
ADD COLUMN quantity INTEGER NOT NULL DEFAULT 0 CHECK (quantity >= 0);

ALTER TABLE selected_drones
ADD COLUMN quantity INTEGER NOT NULL DEFAULT 0 CHECK (quantity >= 0);
