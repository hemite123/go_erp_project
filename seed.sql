CREATE TABLE IF NOT EXISTS products (
    id         SERIAL PRIMARY KEY,
    sku        VARCHAR(100) NOT NULL UNIQUE,
    name       VARCHAR(255) NOT NULL,
    price      INTEGER NOT NULL DEFAULT 0,
    stock      INTEGER NOT NULL DEFAULT 0,
    is_active  BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS stocks (
    id         SERIAL PRIMARY KEY,
    product_id INTEGER REFERENCES products(id) ON DELETE SET NULL,
    type       VARCHAR(50) NOT NULL,
    qty        INTEGER NOT NULL,
    note       TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sales_orders (
    id           SERIAL PRIMARY KEY,
    customer     VARCHAR(255) NOT NULL,
    status       VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    total        INTEGER NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    cancelled_at TIMESTAMPTZ NULL
);

CREATE TABLE IF NOT EXISTS sales_order_items (
    id         SERIAL PRIMARY KEY,
    order_id   INTEGER NOT NULL REFERENCES sales_orders(id) ON DELETE CASCADE,
    sku        VARCHAR(100) NOT NULL REFERENCES products(sku),
    qty        INTEGER NOT NULL,
    unit_price INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_stocks_product_id ON stocks(product_id);
CREATE INDEX IF NOT EXISTS idx_sales_order_items_order_id ON sales_order_items(order_id);
CREATE INDEX IF NOT EXISTS idx_sales_order_items_sku ON sales_order_items(sku);

INSERT INTO products (sku, name, price, stock, is_active)
VALUES
    ('SKU-001', 'Mechanical Keyboard 75%',   750000,  25, TRUE),
    ('SKU-002', 'Wireless Gaming Mouse',      420000,  40, TRUE),
    ('SKU-003', 'USB-C Hub 7-in-1',           310000,  30, TRUE),
    ('SKU-004', '27-inch IPS Monitor',       2850000,  12, TRUE),
    ('SKU-005', 'Desk Mat XL',                 95000,  60, TRUE),
    ('SKU-006', 'Webcam 1080p Full HD',       540000,  18, TRUE),
    ('SKU-007', 'Studio Condenser Mic',       680000,  15, TRUE),
    ('SKU-008', 'Aluminum Laptop Stand',      230000,  35, TRUE),
    ('SKU-009', 'Braided USB-C Cable 2m',      75000, 100, TRUE),
    ('SKU-010', 'Legacy VGA Adapter',          45000,   0, FALSE)
ON CONFLICT (sku) DO NOTHING;