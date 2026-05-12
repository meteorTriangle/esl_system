CREATE TABLE IF NOT EXISTS discount_patterns (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description VARCHAR(255),
    pattern_args JSON,
    discount_timeframe JSON,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
