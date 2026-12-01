CREATE TABLE IF NOT EXISTS applications (
  id INTEGER PRIMARY KEY,
  firm TEXT NOT NULL,
  role TEXT,
  city TEXT,
  channel TEXT NOT NULL CHECK (channel IN ('campus', 'off')),
  cv TEXT,
  status TEXT NOT NULL,
  note TEXT,     -- the status detail, as in closed:<note>
  url TEXT,
  remarks TEXT,
  applied_at TEXT,
  UNIQUE (firm COLLATE NOCASE, url)
);
