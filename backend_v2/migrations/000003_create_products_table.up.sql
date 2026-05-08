CREATE TABLE IF NOT EXISTS discount_patterns (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description VARCHAR(255),
    pattern_args JSON, -- 儲存具體的折扣參數，例如 percentage 的折扣率，bogo 的買幾送幾等
    discount_timeframe JSON, -- 儲存折扣的有效時間範圍，例如開始和結束時間
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS products (
    id VARCHAR(100) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    price DECIMAL(10, 2) NOT NULL,
    original_price DECIMAL(10, 2),
    discount_pattern_id JSON, -- 儲存適用的折扣模式 ID，可以是單一 ID 或多個 ID 的 JSON 陣列
    barcode VARCHAR(100),
    stock_status VARCHAR(50) DEFAULT 'sufficient',
    extra_data JSON,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_discount_pattern FOREIGN KEY (discount_pattern_id) REFERENCES discount_patterns(id) ON DELETE SET NULL
);