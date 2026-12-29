-- What makes the chatbot's character feel alive, see pkg/plugin/chatbot/life.go
-- and initiative.go. guild_id is always the server, also for what comes from
-- direct messages.
ALTER TABLE chatbot_guilds ADD COLUMN IF NOT EXISTS state JSONB NOT NULL DEFAULT '{}';

-- How well the character knows someone.
CREATE TABLE IF NOT EXISTS chatbot_people (
    app_id TEXT NOT NULL REFERENCES apps(id) ON DELETE CASCADE,
    guild_id TEXT NOT NULL,
    user_id TEXT NOT NULL,
    name TEXT NOT NULL,
    -- How often it answered them, and on how many days they wrote.
    replies INTEGER NOT NULL DEFAULT 0,
    days INTEGER NOT NULL DEFAULT 0,
    last_seen TIMESTAMP NOT NULL,
    -- When they were last seen before a long absence, until it welcomed them.
    away_since TIMESTAMP,

    -- Never the year. Zero if it's not known.
    birthday_month INTEGER NOT NULL DEFAULT 0,
    birthday_day INTEGER NOT NULL DEFAULT 0,
    -- Where they told it, as not everyone may know it.
    birthday_channel_id TEXT NOT NULL DEFAULT '',
    birthday_dm BOOLEAN NOT NULL DEFAULT FALSE,
    birthday_message_id BIGINT NOT NULL DEFAULT 0,
    birthday_wished_year INTEGER NOT NULL DEFAULT 0,

    PRIMARY KEY (app_id, guild_id, user_id)
);

-- Things it wants to ask someone about later.
CREATE TABLE IF NOT EXISTS chatbot_plans (
    app_id TEXT NOT NULL REFERENCES apps(id) ON DELETE CASCADE,
    id TEXT NOT NULL,
    guild_id TEXT NOT NULL,
    user_id TEXT NOT NULL,
    channel_id TEXT NOT NULL,
    dm BOOLEAN NOT NULL,
    message_id BIGINT NOT NULL,
    about TEXT NOT NULL,
    due_at TIMESTAMP NOT NULL,

    PRIMARY KEY (app_id, id)
);

CREATE INDEX IF NOT EXISTS chatbot_plans_guild ON chatbot_plans (app_id, guild_id, due_at);

-- Memories of passing things are forgotten after a while.
ALTER TABLE chatbot_memories ADD COLUMN IF NOT EXISTS expires_at TIMESTAMP;
UPDATE chatbot_memories SET expires_at = created_at + INTERVAL '4 days'
WHERE NOT explicit AND content ~* '\m(today|tonight|tomorrow|yesterday|currently|right now|upcoming|soon|this (week|month)|in \w+ (hours?|days?|weeks?)|while driving|heute|morgen|gestern|gerade|bald)\M';

-- Whom it already knows, so nobody starts over as a stranger.
INSERT INTO chatbot_people (app_id, guild_id, user_id, name, replies, days, last_seen)
SELECT m.app_id, m.guild_id, m.author_id, (ARRAY_AGG(m.author_name ORDER BY m.id DESC))[1],
    (SELECT COUNT(*) FROM chatbot_usage u WHERE u.app_id = m.app_id AND u.guild_id = m.guild_id AND u.user_id = m.author_id AND u.purpose = 'chat' AND u.status = 'ok'),
    COUNT(DISTINCT m.created_at::date), MAX(m.created_at)
FROM chatbot_messages m
WHERE NOT m.from_self AND m.guild_id <> ''
    AND NOT EXISTS (SELECT 1 FROM chatbot_opt_outs o WHERE o.app_id = m.app_id AND o.user_id = m.author_id)
GROUP BY m.app_id, m.guild_id, m.author_id
ON CONFLICT DO NOTHING;
