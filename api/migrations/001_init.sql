CREATE TABLE IF NOT EXISTS leads (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  brand text NOT NULL,
  name text NOT NULL,
  whatsapp text NOT NULL,
  utm_source text NOT NULL DEFAULT '',
  utm_medium text NOT NULL DEFAULT '',
  utm_campaign text NOT NULL DEFAULT '',
  utm_content text NOT NULL DEFAULT '',
  utm_term text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT leads_brand_whatsapp_unique UNIQUE (brand, whatsapp)
);
CREATE TABLE IF NOT EXISTS sync_jobs (
  lead_id uuid PRIMARY KEY REFERENCES leads(id) ON DELETE CASCADE,
  status text NOT NULL DEFAULT 'Pending' CHECK (status IN ('Pending','Sent','Failed')),
  attempts integer NOT NULL DEFAULT 0,
  next_attempt_at timestamptz NOT NULL DEFAULT now(),
  last_error text NOT NULL DEFAULT '',
  sent_at timestamptz
);
CREATE INDEX IF NOT EXISTS sync_jobs_due ON sync_jobs(next_attempt_at) WHERE status IN ('Pending','Failed');
CREATE TABLE IF NOT EXISTS crm_records (
  lead_id uuid PRIMARY KEY REFERENCES leads(id) ON DELETE CASCADE,
  ae_name text NOT NULL,
  status text NOT NULL DEFAULT 'Baru' CHECK (status IN ('Baru','Dihubungi','Deal')),
  updated_at timestamptz NOT NULL DEFAULT now()
);
