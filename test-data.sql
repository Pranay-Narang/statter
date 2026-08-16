-- Test database schema for Statter
-- This creates a sample e-commerce database with realistic relationships

-- Drop existing tables if they exist
DROP TABLE IF EXISTS order_items CASCADE;
DROP TABLE IF EXISTS orders CASCADE;
DROP TABLE IF EXISTS products CASCADE;
DROP TABLE IF EXISTS categories CASCADE;
DROP TABLE IF EXISTS customers CASCADE;
DROP TABLE IF EXISTS addresses CASCADE;
DROP TABLE IF EXISTS reviews CASCADE;
DROP TABLE IF EXISTS inventory CASCADE;
DROP TABLE IF EXISTS suppliers CASCADE;

-- Create tables with various relationships

-- Suppliers table
CREATE TABLE suppliers (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) UNIQUE,
    phone VARCHAR(20),
    country VARCHAR(50),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT valid_email CHECK (email ~* '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$')
);

CREATE INDEX idx_suppliers_country ON suppliers(country);

-- Categories table
CREATE TABLE categories (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    description TEXT,
    parent_id INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_parent_category FOREIGN KEY (parent_id)
        REFERENCES categories(id) ON DELETE SET NULL
);

CREATE INDEX idx_categories_parent ON categories(parent_id);

-- Products table
CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    description TEXT,
    category_id INTEGER NOT NULL,
    supplier_id INTEGER,
    price NUMERIC(10, 2) NOT NULL,
    cost NUMERIC(10, 2),
    sku VARCHAR(50) UNIQUE,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_category FOREIGN KEY (category_id)
        REFERENCES categories(id) ON DELETE RESTRICT,
    CONSTRAINT fk_supplier FOREIGN KEY (supplier_id)
        REFERENCES suppliers(id) ON DELETE SET NULL,
    CONSTRAINT valid_price CHECK (price >= 0),
    CONSTRAINT valid_cost CHECK (cost IS NULL OR cost >= 0)
);

CREATE INDEX idx_products_category ON products(category_id);
CREATE INDEX idx_products_supplier ON products(supplier_id);
CREATE INDEX idx_products_price ON products(price);
CREATE INDEX idx_products_active ON products(is_active) WHERE is_active = true;

-- Inventory table
CREATE TABLE inventory (
    id SERIAL PRIMARY KEY,
    product_id INTEGER NOT NULL UNIQUE,
    quantity INTEGER NOT NULL DEFAULT 0,
    reorder_level INTEGER DEFAULT 10,
    last_restock_date DATE,
    CONSTRAINT fk_inventory_product FOREIGN KEY (product_id)
        REFERENCES products(id) ON DELETE CASCADE,
    CONSTRAINT valid_quantity CHECK (quantity >= 0)
);

CREATE INDEX idx_inventory_low_stock ON inventory(product_id)
    WHERE quantity <= reorder_level;

-- Addresses table
CREATE TABLE addresses (
    id SERIAL PRIMARY KEY,
    street VARCHAR(200),
    city VARCHAR(100),
    state VARCHAR(50),
    country VARCHAR(50),
    postal_code VARCHAR(20),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_addresses_city ON addresses(city);
CREATE INDEX idx_addresses_country ON addresses(country);

-- Customers table
CREATE TABLE customers (
    id SERIAL PRIMARY KEY,
    first_name VARCHAR(50) NOT NULL,
    last_name VARCHAR(50) NOT NULL,
    email VARCHAR(100) NOT NULL UNIQUE,
    phone VARCHAR(20),
    address_id INTEGER,
    date_of_birth DATE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_login TIMESTAMP,
    CONSTRAINT fk_customer_address FOREIGN KEY (address_id)
        REFERENCES addresses(id) ON DELETE SET NULL,
    CONSTRAINT valid_customer_email CHECK (email ~* '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$')
);

CREATE INDEX idx_customers_email ON customers(email);
CREATE INDEX idx_customers_name ON customers(last_name, first_name);

-- Orders table
CREATE TABLE orders (
    id SERIAL PRIMARY KEY,
    customer_id INTEGER NOT NULL,
    order_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    status VARCHAR(20) DEFAULT 'pending',
    total_amount NUMERIC(12, 2) NOT NULL,
    shipping_address_id INTEGER,
    notes TEXT,
    CONSTRAINT fk_order_customer FOREIGN KEY (customer_id)
        REFERENCES customers(id) ON DELETE RESTRICT,
    CONSTRAINT fk_shipping_address FOREIGN KEY (shipping_address_id)
        REFERENCES addresses(id) ON DELETE SET NULL,
    CONSTRAINT valid_status CHECK (status IN ('pending', 'processing', 'shipped', 'delivered', 'cancelled')),
    CONSTRAINT valid_total CHECK (total_amount >= 0)
);

CREATE INDEX idx_orders_customer ON orders(customer_id);
CREATE INDEX idx_orders_date ON orders(order_date DESC);
CREATE INDEX idx_orders_status ON orders(status);

-- Order items table
CREATE TABLE order_items (
    id SERIAL PRIMARY KEY,
    order_id INTEGER NOT NULL,
    product_id INTEGER NOT NULL,
    quantity INTEGER NOT NULL,
    unit_price NUMERIC(10, 2) NOT NULL,
    discount NUMERIC(5, 2) DEFAULT 0,
    CONSTRAINT fk_order FOREIGN KEY (order_id)
        REFERENCES orders(id) ON DELETE CASCADE,
    CONSTRAINT fk_order_product FOREIGN KEY (product_id)
        REFERENCES products(id) ON DELETE RESTRICT,
    CONSTRAINT valid_quantity CHECK (quantity > 0),
    CONSTRAINT valid_unit_price CHECK (unit_price >= 0),
    CONSTRAINT valid_discount CHECK (discount >= 0 AND discount <= 100)
);

CREATE INDEX idx_order_items_order ON order_items(order_id);
CREATE INDEX idx_order_items_product ON order_items(product_id);

-- Reviews table
CREATE TABLE reviews (
    id SERIAL PRIMARY KEY,
    product_id INTEGER NOT NULL,
    customer_id INTEGER NOT NULL,
    rating INTEGER NOT NULL,
    title VARCHAR(200),
    comment TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    helpful_count INTEGER DEFAULT 0,
    CONSTRAINT fk_review_product FOREIGN KEY (product_id)
        REFERENCES products(id) ON DELETE CASCADE,
    CONSTRAINT fk_review_customer FOREIGN KEY (customer_id)
        REFERENCES customers(id) ON DELETE CASCADE,
    CONSTRAINT valid_rating CHECK (rating >= 1 AND rating <= 5),
    CONSTRAINT unique_customer_product_review UNIQUE (product_id, customer_id)
);

CREATE INDEX idx_reviews_product ON reviews(product_id);
CREATE INDEX idx_reviews_rating ON reviews(rating);

-- Create a materialized view for product statistics
CREATE MATERIALIZED VIEW product_stats AS
SELECT
    p.id,
    p.name,
    p.price,
    COUNT(DISTINCT oi.order_id) as order_count,
    COALESCE(SUM(oi.quantity), 0) as total_sold,
    COALESCE(AVG(r.rating), 0) as avg_rating,
    COUNT(DISTINCT r.id) as review_count,
    i.quantity as stock_quantity
FROM products p
LEFT JOIN order_items oi ON p.id = oi.product_id
LEFT JOIN reviews r ON p.id = r.product_id
LEFT JOIN inventory i ON p.id = i.product_id
GROUP BY p.id, p.name, p.price, i.quantity;

CREATE UNIQUE INDEX idx_product_stats_id ON product_stats(id);

-- Insert sample data

-- Suppliers
INSERT INTO suppliers (name, email, phone, country) VALUES
('TechSupply Inc', 'contact@techsupply.com', '+1-555-0101', 'USA'),
('Global Electronics', 'sales@globalelec.com', '+44-20-7123-4567', 'UK'),
('Asian Manufacturing', 'info@asianmfg.com', '+86-10-1234-5678', 'China'),
('Euro Components', 'hello@eurocomp.eu', '+49-30-1234567', 'Germany');

-- Categories
INSERT INTO categories (name, description, parent_id) VALUES
('Electronics', 'Electronic devices and accessories', NULL),
('Computers', 'Desktop and laptop computers', 1),
('Mobile Devices', 'Smartphones and tablets', 1),
('Accessories', 'Electronic accessories', 1),
('Home & Garden', 'Home and garden products', NULL),
('Furniture', 'Home furniture', 5),
('Kitchen', 'Kitchen appliances and tools', 5);

-- Products
INSERT INTO products (name, description, category_id, supplier_id, price, cost, sku) VALUES
('Laptop Pro 15"', 'High-performance laptop with 16GB RAM', 2, 1, 1299.99, 899.99, 'LAP-PRO-15'),
('Smartphone X', '5G smartphone with 128GB storage', 3, 2, 799.99, 549.99, 'PHN-X-128'),
('Wireless Mouse', 'Ergonomic wireless mouse', 4, 1, 29.99, 12.99, 'MOU-WLS-01'),
('USB-C Hub', '7-in-1 USB-C hub adapter', 4, 3, 49.99, 22.99, 'HUB-7IN1'),
('4K Monitor 27"', 'Ultra HD 4K monitor', 2, 2, 399.99, 249.99, 'MON-4K-27'),
('Mechanical Keyboard', 'RGB mechanical gaming keyboard', 4, 1, 149.99, 79.99, 'KBD-MECH-RGB'),
('Office Chair', 'Ergonomic office chair', 6, 4, 299.99, 159.99, 'CHR-OFF-ERG'),
('Coffee Maker', 'Programmable coffee maker', 7, 4, 89.99, 45.99, 'COF-PROG-01'),
('Tablet 10"', '10-inch tablet with WiFi', 3, 2, 329.99, 199.99, 'TAB-10-WIFI'),
('Desk Lamp', 'LED desk lamp with USB port', 6, 3, 39.99, 18.99, 'LMP-DSK-LED');

-- Inventory
INSERT INTO inventory (product_id, quantity, reorder_level, last_restock_date) VALUES
(1, 45, 10, '2025-12-15'),
(2, 120, 20, '2026-01-10'),
(3, 230, 50, '2026-01-05'),
(4, 95, 25, '2025-12-20'),
(5, 67, 15, '2026-01-08'),
(6, 88, 20, '2025-12-28'),
(7, 34, 10, '2025-11-30'),
(8, 52, 15, '2026-01-12'),
(9, 78, 20, '2026-01-07'),
(10, 145, 30, '2026-01-14');

-- Addresses
INSERT INTO addresses (street, city, state, country, postal_code) VALUES
('123 Main St', 'New York', 'NY', 'USA', '10001'),
('456 Oak Ave', 'Los Angeles', 'CA', 'USA', '90001'),
('789 Elm St', 'Chicago', 'IL', 'USA', '60601'),
('321 Pine Rd', 'London', NULL, 'UK', 'SW1A 1AA'),
('654 Maple Dr', 'Toronto', 'ON', 'Canada', 'M5H 2N2'),
('987 Cedar Ln', 'Sydney', 'NSW', 'Australia', '2000'),
('147 Birch Ct', 'Berlin', NULL, 'Germany', '10115'),
('258 Spruce Way', 'Paris', NULL, 'France', '75001');

-- Customers
INSERT INTO customers (first_name, last_name, email, phone, address_id, date_of_birth, last_login) VALUES
('John', 'Doe', 'john.doe@email.com', '+1-555-0201', 1, '1985-06-15', '2026-01-16 10:30:00'),
('Jane', 'Smith', 'jane.smith@email.com', '+1-555-0202', 2, '1990-03-22', '2026-01-15 14:20:00'),
('Bob', 'Johnson', 'bob.j@email.com', '+1-555-0203', 3, '1988-11-08', '2026-01-14 09:15:00'),
('Alice', 'Williams', 'alice.w@email.com', '+44-20-5550204', 4, '1992-07-30', '2026-01-17 08:45:00'),
('Charlie', 'Brown', 'charlie.b@email.com', '+1-416-5550205', 5, '1987-01-12', '2026-01-13 16:30:00'),
('Diana', 'Davis', 'diana.d@email.com', '+61-2-5550206', 6, '1995-09-05', '2026-01-16 11:20:00'),
('Eve', 'Miller', 'eve.m@email.com', '+49-30-5550207', 7, '1989-04-18', '2026-01-15 13:10:00'),
('Frank', 'Wilson', 'frank.w@email.com', '+33-1-5550208', 8, '1993-12-25', '2026-01-17 07:55:00');

-- Orders
INSERT INTO orders (customer_id, order_date, status, total_amount, shipping_address_id) VALUES
(1, '2026-01-10 14:23:00', 'delivered', 1349.98, 1),
(2, '2026-01-11 09:15:00', 'shipped', 829.98, 2),
(3, '2026-01-12 16:45:00', 'processing', 449.97, 3),
(4, '2026-01-13 11:30:00', 'delivered', 399.99, 4),
(5, '2026-01-14 13:20:00', 'pending', 89.99, 5),
(1, '2026-01-15 10:10:00', 'processing', 179.98, 1),
(6, '2026-01-15 15:35:00', 'shipped', 1299.99, 6),
(7, '2026-01-16 08:50:00', 'pending', 329.99, 7),
(2, '2026-01-16 14:25:00', 'processing', 249.98, 2),
(8, '2026-01-17 09:40:00', 'pending', 599.98, 8);

-- Order items
INSERT INTO order_items (order_id, product_id, quantity, unit_price, discount) VALUES
(1, 1, 1, 1299.99, 0),
(1, 3, 1, 29.99, 0),
(1, 4, 1, 49.99, 10),
(2, 2, 1, 799.99, 0),
(2, 3, 1, 29.99, 0),
(3, 4, 3, 49.99, 5),
(3, 6, 2, 149.99, 0),
(4, 5, 1, 399.99, 0),
(5, 8, 1, 89.99, 0),
(6, 3, 2, 29.99, 0),
(6, 4, 2, 49.99, 15),
(6, 10, 1, 39.99, 0),
(7, 1, 1, 1299.99, 0),
(8, 9, 1, 329.99, 0),
(9, 6, 1, 149.99, 0),
(9, 3, 1, 29.99, 0),
(9, 10, 2, 39.99, 0),
(10, 2, 1, 799.99, 0);

-- Reviews
INSERT INTO reviews (product_id, customer_id, rating, title, comment, helpful_count) VALUES
(1, 1, 5, 'Excellent laptop!', 'Very fast and reliable. Great for work and gaming.', 15),
(1, 4, 4, 'Good but pricey', 'Performance is great but could be cheaper.', 8),
(2, 2, 5, 'Best phone ever', 'Camera quality is amazing, battery lasts all day.', 23),
(3, 3, 4, 'Solid mouse', 'Comfortable to use, good battery life.', 5),
(4, 5, 5, 'Must-have accessory', 'So many ports! Perfect for my laptop.', 12),
(5, 4, 5, 'Stunning display', 'Colors are vibrant, perfect for photo editing.', 18),
(6, 1, 5, 'Best keyboard', 'Typing feel is amazing, RGB looks great.', 20),
(7, 5, 4, 'Comfortable chair', 'Good support, but assembly was tricky.', 7),
(8, 8, 3, 'Decent coffee maker', 'Works fine but a bit loud.', 3),
(9, 7, 4, 'Good tablet', 'Great for reading and browsing.', 9);

-- Refresh the materialized view
REFRESH MATERIALIZED VIEW product_stats;

-- Add some statistics by running ANALYZE
ANALYZE;

-- Display summary
SELECT 'Database seeded successfully!' as status;
SELECT
    'Tables created: ' || count(*) as info
FROM information_schema.tables
WHERE table_schema = 'public' AND table_type = 'BASE TABLE';

SELECT
    'Total records: ' ||
    (SELECT count(*) FROM suppliers) || ' suppliers, ' ||
    (SELECT count(*) FROM categories) || ' categories, ' ||
    (SELECT count(*) FROM products) || ' products, ' ||
    (SELECT count(*) FROM customers) || ' customers, ' ||
    (SELECT count(*) FROM orders) || ' orders, ' ||
    (SELECT count(*) FROM order_items) || ' order items' as summary;
