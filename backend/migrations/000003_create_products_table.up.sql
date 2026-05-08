CREATE TABLE IF NOT EXISTS discount_patterns (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description VARCHAR(255),
    pattern_type VARCHAR(50) NOT NULL, -- 例如: percentage(打折), bogo(買一送一), fixed_price(均一價)
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS products (
    id VARCHAR(100) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    price DECIMAL(10, 2) NOT NULL,
    original_price DECIMAL(10, 2),
    discount_pattern_id INT,
    barcode VARCHAR(100),
    stock_status VARCHAR(50) DEFAULT 'sufficient',
    extra_data JSON,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_discount_pattern FOREIGN KEY (discount_pattern_id) REFERENCES discount_patterns(id) ON DELETE SET NULL
);