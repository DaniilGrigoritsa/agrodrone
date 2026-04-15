CREATE TYPE organization_kind AS ENUM ('COMPANY', 'INDIVIDUAL');
CREATE TYPE organization_type AS ENUM ('LEGAL_ENTITY', 'INDIVIDUAL_ENTITY');
CREATE TYPE order_status AS ENUM ('In progress', 'Processed', 'Completed', 'Cancelled');
CREATE TYPE user_role AS ENUM ('CONTRACTOR', 'MANAGER', 'OPERATOR', 'DRONE_SUPPLIER', 'MATERIAL_SUPPLIER');

CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(100) UNIQUE NOT NULL
        CHECK (email ~* '^[A-Za-z0-9._%-]+@[A-Za-z0-9.-]+[.][A-Za-z]+$'),
    phone VARCHAR(20) UNIQUE NOT NULL
        CHECK (phone ~ '^\+?[0-9]{7,15}$'),
    user_role user_role NOT NULL,
	first_name VARCHAR(50) NOT NULL,
    last_name VARCHAR(50) NOT NULL,
    surname VARCHAR(50),
    email_verified BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS contractors (
    id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    organization organization_kind NOT NULL,
    organization_name VARCHAR(100) NOT NULL,
    organization_type organization_type NOT NULL,
    INN VARCHAR(12) NOT NULL,
    KPP VARCHAR(9) NOT NULL,
    OKPO_code VARCHAR(14),
    address_ur VARCHAR(100) NOT NULL,
    address_fact VARCHAR(100) NOT NULL
);

CREATE TABLE IF NOT EXISTS otp_codes (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    code VARCHAR(6) NOT NULL,
    purpose VARCHAR(50) NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS auth_secrets (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    password_hash VARCHAR(255) NOT NULL,
    salt VARCHAR(100),
    recovery_codes TEXT[],
    last_changed TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS drones (
    id SERIAL PRIMARY KEY,
    drone_name VARCHAR(100) NOT NULL,
    battery_charge_time DECIMAL(8,2) NOT NULL,
    flight_time DECIMAL(8,2) NOT NULL,
    spraying_width DECIMAL(8,2),
    max_wind_speed DECIMAL(8,2) NOT NULL,
    max_flight_speed DECIMAL(8,2) NOT NULL,
    max_working_speed DECIMAL(8,2) NOT NULL
);

CREATE TABLE IF NOT EXISTS types_of_processing (
    id SERIAL PRIMARY KEY,
    type_name VARCHAR(30) NOT NULL,
    type_description VARCHAR(100)
);

CREATE TABLE IF NOT EXISTS recommended_drones_process (
    type_id INTEGER,
    drone_id INTEGER,
    PRIMARY KEY (type_id, drone_id),
    FOREIGN KEY (type_id) REFERENCES types_of_processing(id) ON DELETE CASCADE,
    FOREIGN KEY (drone_id) REFERENCES drones(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS orders (
    id SERIAL PRIMARY KEY,
    contractor_id INTEGER,
    type_process_id INTEGER,
    status order_status NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    data_start TIMESTAMP NOT NULL,
    data_end TIMESTAMP NOT NULL,
    materials_provided BOOLEAN NOT NULL DEFAULT FALSE,
    FOREIGN KEY (contractor_id) REFERENCES contractors(id),
    FOREIGN KEY (type_process_id) REFERENCES types_of_processing(id)
);

CREATE TABLE IF NOT EXISTS materials (
    id SERIAL PRIMARY KEY,
    materials_type VARCHAR(100) NOT NULL,
    materials_name VARCHAR(100) NOT NULL,
    amount INTEGER NOT NULL DEFAULT 0,
    status VARCHAR(50) NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS fields (
    id SERIAL PRIMARY KEY,
    cadastral_number VARCHAR(12) NOT NULL,
    map_file bytea
);

CREATE TABLE IF NOT EXISTS field_orders (
    field_id INTEGER,
    order_id INTEGER,
    PRIMARY KEY (field_id, order_id),
    FOREIGN KEY (field_id) REFERENCES fields(id) ON DELETE CASCADE,
    FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS active_orders (
    id SERIAL PRIMARY KEY,
    expected_completion TIMESTAMP NOT NULL,
    FOREIGN KEY (id) REFERENCES orders(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS selected_materials (
    id SERIAL PRIMARY KEY,
    order_id INTEGER,
    material_id INTEGER,
    amount INTEGER NOT NULL,
    FOREIGN KEY (order_id) REFERENCES active_orders(id) ON DELETE CASCADE,
    FOREIGN KEY (material_id) REFERENCES materials(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS selected_drones (
    id SERIAL PRIMARY KEY,
    drone_id INTEGER NOT NULL,
    order_id INTEGER NOT NULL,
    start_date TIMESTAMP NOT NULL,
    end_date TIMESTAMP NULL,
    FOREIGN KEY (drone_id) REFERENCES drones(id) ON DELETE CASCADE,
    FOREIGN KEY (order_id) REFERENCES active_orders(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS reviews (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    text TEXT NOT NULL
);
