CREATE TABLE pharmacy_slug_history (
  slug VARCHAR PRIMARY KEY,
  pharmacy_id UUID NOT NULL,

  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

  FOREIGN KEY (pharmacy_id) REFERENCES pharmacies (id) ON DELETE CASCADE
);

-- Index records by pharmacy
CREATE INDEX idx_pharmacy_slug_history_pharmacy ON pharmacy_slug_history (pharmacy_id);
