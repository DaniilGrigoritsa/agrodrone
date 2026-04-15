CREATE TABLE IF NOT EXISTS drones_spraying_params (
    id SERIAL PRIMARY KEY,
    drone_id INT NOT NULL REFERENCES drones(id) ON DELETE CASCADE,
    flow_rate FLOAT NOT NULL,
    capacity FLOAT NOT NULL,
    width FLOAT NOT NULL
);

CREATE TABLE IF NOT EXISTS drones_spreading_params (
    id SERIAL PRIMARY KEY,
    drone_id INT NOT NULL REFERENCES drones(id) ON DELETE CASCADE,
    flow_rate FLOAT NOT NULL,
    capacity FLOAT NOT NULL,
    width FLOAT NOT NULL
);
