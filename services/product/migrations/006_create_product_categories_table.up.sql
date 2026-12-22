CREATE TABLE product_categories (
  product_id UUID NOT NULL,
  category_id INT NOT NULL,

  PRIMARY KEY (product_id, category_id),

  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

  FOREIGN KEY (product_id) REFERENCES products (id) ON DELETE CASCADE,
  FOREIGN KEY (category_id) REFERENCES categories (id) ON DELETE CASCADE
);

-- Index records by category
CREATE INDEX idx_product_categories_category ON product_categories (category_id);
