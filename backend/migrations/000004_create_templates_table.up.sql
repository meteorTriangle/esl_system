CREATE TABLE IF NOT EXISTS templates (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    width INT NOT NULL,
    height INT NOT NULL,
    color_mode VARCHAR(10) NOT NULL DEFAULT 'BW', -- 顏色模式: BW, BWR, BYWR
    panel_model VARCHAR(100) DEFAULT '', -- 面板型號
    font_family VARCHAR(255) DEFAULT 'NotoSansSC-Regular.ttf', -- 字體檔案名稱
    layout_config TEXT, -- JSON 格式的佈局配置
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);