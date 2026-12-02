CREATE TABLE IF NOT EXISTS applications (
  id INTEGER PRIMARY KEY,
  firm TEXT NOT NULL,
  role TEXT,
  city TEXT,
  channel TEXT NOT NULL CHECK (channel IN ('campus', 'off')),
  cv TEXT,
  status TEXT NOT NULL CHECK (status IN ('submitted', 'progress', 'offer', 'needs-you', 'skipped', 'closed')),
  note TEXT CHECK ((note IS NOT NULL) = (status IN ('progress', 'closed'))),  -- required by progress:<note> and closed:<note>, refused elsewhere
  url TEXT,
  remarks TEXT,
  applied_at TEXT,
  UNIQUE (firm COLLATE NOCASE, url)
);

CREATE TABLE IF NOT EXISTS messages (
  account TEXT NOT NULL,  -- the address it came in on, e.g. asha.rao@example.com
  uid INTEGER NOT NULL,
  thread_id TEXT,
  message_id TEXT,
  in_reply_to TEXT,
  sender TEXT,
  subject TEXT,
  snippet TEXT,
  date TEXT,  -- UTC
  class TEXT NOT NULL CHECK (class IN ('sent', 'noise', 'ack', 'bounce', 'linkedin', 'placecom', 'rejection', 'progress', 'offer', 'human-asks')),
  firm TEXT,
  start TEXT,  -- a progress mail's test or interview start, in the profile's time zone
  handled INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (account, uid)
);

CREATE TABLE IF NOT EXISTS mailboxes (
  account TEXT PRIMARY KEY,  -- the address, as in messages
  uidvalidity TEXT NOT NULL,
  last_uid INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS reviews (
  id INTEGER PRIMARY KEY,
  channel TEXT NOT NULL,
  firm TEXT,  -- NULL for a reply in a thread
  person TEXT NOT NULL,
  cv TEXT,
  why TEXT,
  draft TEXT NOT NULL,  -- the text as first queued; an edit changes only text
  text TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'sent', 'dropped', 'failed')),
  created_at TEXT NOT NULL,
  handled_at TEXT  -- when it last left pending: approved, dropped, sent or failed
);

CREATE TABLE IF NOT EXISTS sends (
  id INTEGER PRIMARY KEY,
  review_id INTEGER REFERENCES reviews (id),
  channel TEXT NOT NULL,
  firm TEXT,
  text TEXT,
  result TEXT NOT NULL,  -- sent, or failed: <why>; a failed send counts against the limits, as it may have gone out
  sent_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS limits (name TEXT PRIMARY KEY, n INTEGER NOT NULL CHECK (n >= 0));

CREATE TABLE IF NOT EXISTS events (
  id INTEGER PRIMARY KEY,
  kind TEXT NOT NULL,  -- INTERVIEW or TEST
  company TEXT NOT NULL,
  start TEXT NOT NULL,  -- in the profile's time zone, as messages.start
  what TEXT,
  UNIQUE (company COLLATE NOCASE, start)  -- a reminder names the same slot again
);
