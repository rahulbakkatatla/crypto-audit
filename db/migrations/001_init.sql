-- crypto-BOM storage schema (Postgres)
CREATE TABLE IF NOT EXISTS scans (
    id          TEXT PRIMARY KEY,
    target      TEXT NOT NULL,
    tool_version TEXT NOT NULL,
    started_at  TIMESTAMPTZ NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    raw         JSONB NOT NULL
);

CREATE TABLE IF NOT EXISTS findings (
    id          BIGSERIAL PRIMARY KEY,
    scan_id     TEXT NOT NULL REFERENCES scans(id) ON DELETE CASCADE,
    file        TEXT NOT NULL,
    line        INT NOT NULL DEFAULT 0,
    kind        TEXT NOT NULL,
    algorithm   TEXT NOT NULL,
    api         TEXT,
    risk        TEXT NOT NULL,
    replacement TEXT,
    evidence    TEXT,
    note        TEXT
);
CREATE INDEX IF NOT EXISTS idx_findings_scan ON findings(scan_id);
CREATE INDEX IF NOT EXISTS idx_findings_risk ON findings(risk);
CREATE INDEX IF NOT EXISTS idx_findings_algo ON findings(algorithm);

CREATE TABLE IF NOT EXISTS config_refs (
    id          BIGSERIAL PRIMARY KEY,
    scan_id     TEXT NOT NULL REFERENCES scans(id) ON DELETE CASCADE,
    file        TEXT NOT NULL,
    key         TEXT NOT NULL,
    canonical   TEXT NOT NULL,
    placeholder BOOLEAN NOT NULL DEFAULT false
);
CREATE INDEX IF NOT EXISTS idx_configrefs_canonical ON config_refs(canonical);

CREATE TABLE IF NOT EXISTS contract_edges (
    id          BIGSERIAL PRIMARY KEY,
    key         TEXT NOT NULL,
    canonical   TEXT NOT NULL,
    confidence  TEXT NOT NULL,
    note        TEXT
);
CREATE INDEX IF NOT EXISTS idx_edges_canonical ON contract_edges(canonical);
