CREATE TABLE IF NOT EXISTS locations (
    id         SERIAL PRIMARY KEY,
    name       TEXT NOT NULL,
    building   TEXT,
    room       TEXT
);

CREATE TABLE IF NOT EXISTS employees (
    id         SERIAL PRIMARY KEY,
    full_name  TEXT NOT NULL,
    email      TEXT UNIQUE,
    department TEXT
);

CREATE TABLE IF NOT EXISTS computers (
    id               SERIAL PRIMARY KEY,
    inventory_number TEXT UNIQUE NOT NULL,
    hostname         TEXT NOT NULL,
    manufacturer     TEXT,
    model            TEXT,
    cpu              TEXT,
    ram_gb           INT,
    storage_gb       INT,
    os               TEXT,
    status           TEXT NOT NULL DEFAULT 'in_use',
    location_id      INT REFERENCES locations(id) ON DELETE SET NULL,
    employee_id      INT REFERENCES employees(id) ON DELETE SET NULL,
    purchase_date    DATE,
    warranty_until   DATE,
    notes            TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_computers_hostname  ON computers (hostname);
CREATE INDEX IF NOT EXISTS idx_computers_inventory ON computers (inventory_number);
CREATE INDEX IF NOT EXISTS idx_computers_status    ON computers (status);