CREATE TABLE product_images (
  id UUID PRIMARY KEY,
  product_id UUID NOT NULL,

  name VARCHAR NOT NULL,
  image_key VARCHAR NOT NULL,
  alt_text VARCHAR,
  sort_order SMALLINT NOT NULL,

  UNIQUE (product_id, sort_order) DEFERRABLE INITIALLY DEFERRED,

  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

  FOREIGN KEY (product_id) REFERENCES products (id) ON DELETE CASCADE
);
