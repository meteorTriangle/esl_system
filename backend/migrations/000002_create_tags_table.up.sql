CREATE TABLE IF NOT EXISTS tags (
    mac_address VARCHAR(50) PRIMARY KEY,
    gateway_id VARCHAR(36) NOT NULL,
    product_id VARCHAR(255) NULL,
    template_id VARCHAR(36) NOT NULL,
    screen_size VARCHAR(50) NOT NULL,
    color_type VARCHAR(50) NOT NULL,
    battery_voltage FLOAT,
    refresh_count INT DEFAULT 0,
    firmware_version VARCHAR(50),
    current_image_url TEXT,
    sync_status VARCHAR(50) DEFAULT 'pending',
    last_refresh_at TIMESTAMP NULL,
    last_heartbeat_at TIMESTAMP NULL,
    CONSTRAINT fk_gateway_id FOREIGN KEY (gateway_id) REFERENCES gateways(id) ON DELETE RESTRICT
);