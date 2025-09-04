-- products: satu produk stok terbatas
CREATE TABLE products (
  id BIGSERIAL PRIMARY KEY,
  sku TEXT UNIQUE NOT NULL,
  stock INT NOT NULL CHECK (stock >= 0),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
INSERT INTO products (sku, stock) VALUES ('SKU-ONLY-ONE', 100);

-- orders
CREATE TABLE orders (
  id BIGSERIAL PRIMARY KEY,
  product_id BIGINT NOT NULL REFERENCES products(id),
  quantity INT NOT NULL CHECK (quantity > 0),
  buyer_id TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'CREATED',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- transactions (seed ~1M rows, multi merchant & days)
CREATE TABLE transactions (
  id BIGSERIAL PRIMARY KEY,
  merchant_id TEXT NOT NULL,
  amount_cents BIGINT NOT NULL,
  fee_cents BIGINT NOT NULL,
  status TEXT NOT NULL,
  paid_at TIMESTAMPTZ NOT NULL
);

-- settlements (unik per merchant_id+date)
CREATE TABLE settlements (
  id BIGSERIAL PRIMARY KEY,
  merchant_id TEXT NOT NULL,
  date DATE NOT NULL,
  gross_cents BIGINT NOT NULL,
  fee_cents BIGINT NOT NULL,
  net_cents BIGINT NOT NULL,
  txn_count INT NOT NULL,
  generated_at TIMESTAMPTZ NOT NULL,
  unique_run_id UUID NOT NULL,
  UNIQUE (merchant_id, date)
);

-- jobs metadata
CREATE TABLE jobs (
  id UUID PRIMARY KEY,
  type TEXT NOT NULL, -- "SETTLEMENT"
  status TEXT NOT NULL, -- QUEUED/RUNNING/COMPLETED/FAILED/CANCELLED
  from_date DATE NOT NULL,
  to_date DATE NOT NULL,
  total BIGINT NOT NULL DEFAULT 0,
  processed BIGINT NOT NULL DEFAULT 0,
  result_path TEXT,
  cancel_requested BOOLEAN NOT NULL DEFAULT FALSE,
  error_text TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Indexes for performance
CREATE INDEX idx_txn_paidat ON transactions(paid_at);
CREATE INDEX idx_txn_status ON transactions(status);
CREATE INDEX idx_txn_status_paidat ON transactions(status, paid_at);
CREATE INDEX idx_jobs_status ON jobs(status);
CREATE INDEX idx_jobs_type ON jobs(type);