-- Directus e-commerce collections schema (MySQL 8 / MyDB compatible)
-- Collections: categories, products, orders, order_items

CREATE TABLE IF NOT EXISTS categories (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(120) NOT NULL,
    slug VARCHAR(120) NOT NULL UNIQUE,
    description TEXT,
    sort INT NOT NULL DEFAULT 0,
    status VARCHAR(32) NOT NULL DEFAULT 'published',
    date_created TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS products (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    slug VARCHAR(200) NOT NULL UNIQUE,
    sku VARCHAR(64) NOT NULL UNIQUE,
    category INT,
    price DECIMAL(10, 2) NOT NULL DEFAULT 0.00,
    compare_price DECIMAL(10, 2) DEFAULT NULL,
    stock INT NOT NULL DEFAULT 0,
    summary VARCHAR(500),
    description TEXT,
    material VARCHAR(120),
    origin VARCHAR(120),
    image CHAR(36) DEFAULT NULL,
    image_url VARCHAR(500) DEFAULT NULL,
    featured TINYINT(1) NOT NULL DEFAULT 0,
    status VARCHAR(32) NOT NULL DEFAULT 'published',
    accent_tone VARCHAR(32) DEFAULT 'stone',
    date_created TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_products_category (category),
    INDEX idx_products_status (status)
);

CREATE TABLE IF NOT EXISTS orders (
    id INT AUTO_INCREMENT PRIMARY KEY,
    order_no VARCHAR(64) NOT NULL UNIQUE,
    customer_name VARCHAR(120) NOT NULL,
    customer_email VARCHAR(200) DEFAULT '',
    customer_phone VARCHAR(64) NOT NULL,
    shipping_address TEXT NOT NULL,
    payment_method VARCHAR(32) NOT NULL DEFAULT 'online',
    note VARCHAR(500) DEFAULT '',
    status VARCHAR(32) NOT NULL DEFAULT 'confirmed',
    subtotal DECIMAL(10, 2) NOT NULL DEFAULT 0.00,
    shipping_fee DECIMAL(10, 2) NOT NULL DEFAULT 0.00,
    total_amount DECIMAL(10, 2) NOT NULL DEFAULT 0.00,
    date_created TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_orders_order_no (order_no),
    INDEX idx_orders_status (status)
);

CREATE TABLE IF NOT EXISTS order_items (
    id INT AUTO_INCREMENT PRIMARY KEY,
    `order` INT NOT NULL,
    product INT DEFAULT NULL,
    product_slug VARCHAR(200) DEFAULT '',
    product_name VARCHAR(200) NOT NULL,
    unit_price DECIMAL(10, 2) NOT NULL DEFAULT 0.00,
    quantity INT NOT NULL DEFAULT 1,
    subtotal DECIMAL(10, 2) NOT NULL DEFAULT 0.00,
    INDEX idx_order_items_order (`order`),
    INDEX idx_order_items_product (product)
);
