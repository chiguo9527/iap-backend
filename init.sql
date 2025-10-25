CREATE DATABASE IF NOT EXISTS surflare CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE surflare;

CREATE TABLE IF NOT EXISTS purchase_records (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    purchase_id VARCHAR(255) UNIQUE NOT NULL,
    order_id VARCHAR(255) NOT NULL,
    product_id VARCHAR(255) NOT NULL,
    platform VARCHAR(50) NOT NULL,
    user_id BIGINT NOT NULL,
    receipt_data TEXT,
    platform_order_id TEXT,
    purchase_token VARCHAR(512),
    verified BOOLEAN DEFAULT FALSE,
    consumed BOOLEAN DEFAULT FALSE,
    verification_response TEXT,
    purchase_time DATETIME,
    verified_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    INDEX idx_purchase_id (purchase_id),
    INDEX idx_user_id (user_id),
    INDEX idx_platform (platform),
    INDEX idx_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;