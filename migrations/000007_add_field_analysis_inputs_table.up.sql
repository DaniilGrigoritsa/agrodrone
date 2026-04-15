CREATE TABLE IF NOT EXISTS field_analysis_inputs (
    id         SERIAL PRIMARY KEY,
    order_id   INTEGER NOT NULL,
    index_name VARCHAR(10) NOT NULL,
    payload    JSONB NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (order_id) REFERENCES orders(id)
);
