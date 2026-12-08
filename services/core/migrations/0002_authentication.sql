-- FR1 / MI-05: the Core owns accounts and browser sessions.
CREATE TABLE users (
    id TEXT NOT NULL PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('PASSENGER', 'STAFF')),
    created_at TEXT NOT NULL
);

CREATE TABLE auth_sessions (
    id_hash TEXT NOT NULL PRIMARY KEY,
    user_id TEXT REFERENCES users(id),
    csrf_token TEXT NOT NULL,
    created_at TEXT NOT NULL,
    last_seen_at TEXT NOT NULL,
    expires_at TEXT NOT NULL
);
CREATE INDEX auth_sessions_by_expiration ON auth_sessions (expires_at);
CREATE INDEX auth_sessions_by_activity ON auth_sessions (last_seen_at) WHERE user_id IS NOT NULL;
