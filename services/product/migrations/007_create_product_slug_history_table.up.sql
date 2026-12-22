CREATE TABLE product_slug_history (
  slug VARCHAR NOT NULL,
  pharmacy_id UUID NOT NULL,

  PRIMARY KEY (slug, pharmacy_id),

  product_id UUID NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

  FOREIGN KEY (product_id) REFERENCES products (id) ON DELETE CASCADE
);

-- Index records by product
CREATE INDEX idx_product_slug_history_product ON product_slug_history (product_id);
