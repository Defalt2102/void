-- Messages the admins show users in the dashboard, to one user or to everyone
-- if user_id is null.
CREATE TABLE IF NOT EXISTS user_popups (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    user_id TEXT REFERENCES users(id) ON DELETE CASCADE,
    created_by_user_id TEXT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS user_popups_created_at ON user_popups (created_at);

-- Who closed a popup, so they don't see it again.
CREATE TABLE IF NOT EXISTS user_popup_reads (
    popup_id TEXT NOT NULL REFERENCES user_popups(id) ON DELETE CASCADE,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    read_at TIMESTAMP NOT NULL,
    PRIMARY KEY (popup_id, user_id)
);
