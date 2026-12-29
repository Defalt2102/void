-- Data of the chatbot plugin, see pkg/plugin/chatbot. Everything belongs to an
-- app and a server. IDs of messages are numbers, as they're compared to find
-- out which one is newer.
CREATE TABLE IF NOT EXISTS chatbot_guilds (
    app_id TEXT NOT NULL REFERENCES apps(id) ON DELETE CASCADE,
    guild_id TEXT NOT NULL,
    settings JSONB NOT NULL,

    PRIMARY KEY (app_id, guild_id)
);

CREATE TABLE IF NOT EXISTS chatbot_channels (
    app_id TEXT NOT NULL REFERENCES apps(id) ON DELETE CASCADE,
    channel_id TEXT NOT NULL,
    guild_id TEXT NOT NULL,
    settings JSONB NOT NULL DEFAULT '{}',
    tracked BOOLEAN NOT NULL DEFAULT FALSE,
    summary TEXT NOT NULL DEFAULT '',
    summary_until BIGINT NOT NULL DEFAULT 0,
    cleared_until BIGINT NOT NULL DEFAULT 0,

    PRIMARY KEY (app_id, channel_id)
);

CREATE INDEX IF NOT EXISTS chatbot_channels_guild ON chatbot_channels (app_id, guild_id);

CREATE TABLE IF NOT EXISTS chatbot_messages (
    app_id TEXT NOT NULL REFERENCES apps(id) ON DELETE CASCADE,
    id BIGINT NOT NULL,
    guild_id TEXT NOT NULL,
    channel_id TEXT NOT NULL,
    author_id TEXT NOT NULL,
    author_name TEXT NOT NULL,
    from_self BOOLEAN NOT NULL,
    content TEXT NOT NULL,
    reply_to_id BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL,

    PRIMARY KEY (app_id, id)
);

CREATE INDEX IF NOT EXISTS chatbot_messages_channel ON chatbot_messages (app_id, channel_id, id);
CREATE INDEX IF NOT EXISTS chatbot_messages_author ON chatbot_messages (app_id, guild_id, author_id, id);
CREATE INDEX IF NOT EXISTS chatbot_messages_created_at ON chatbot_messages (app_id, created_at);

CREATE TABLE IF NOT EXISTS chatbot_memories (
    app_id TEXT NOT NULL REFERENCES apps(id) ON DELETE CASCADE,
    id TEXT NOT NULL,
    guild_id TEXT NOT NULL,
    -- Empty for memories about the server.
    user_id TEXT NOT NULL,
    -- Empty for memories that can come up in every channel.
    channel_id TEXT NOT NULL,
    message_id BIGINT NOT NULL DEFAULT 0,
    content TEXT NOT NULL,
    explicit BOOLEAN NOT NULL,
    confidence DOUBLE PRECISION NOT NULL,
    relevance DOUBLE PRECISION NOT NULL,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,

    PRIMARY KEY (app_id, id)
);

CREATE INDEX IF NOT EXISTS chatbot_memories_user ON chatbot_memories (app_id, guild_id, user_id);

-- Members who don't want to be remembered.
CREATE TABLE IF NOT EXISTS chatbot_opt_outs (
    app_id TEXT NOT NULL REFERENCES apps(id) ON DELETE CASCADE,
    user_id TEXT NOT NULL,

    PRIMARY KEY (app_id, user_id)
);

-- Requests to models. They stay when their app is deleted, or that would get
-- around the host's limits.
CREATE TABLE IF NOT EXISTS chatbot_usage (
    id BIGSERIAL PRIMARY KEY,
    app_id TEXT NOT NULL,
    guild_id TEXT NOT NULL,
    channel_id TEXT NOT NULL,
    user_id TEXT NOT NULL,
    purpose TEXT NOT NULL,
    model TEXT NOT NULL,
    status TEXT NOT NULL,
    input_tokens BIGINT NOT NULL,
    output_tokens BIGINT NOT NULL,
    cost_usd DOUBLE PRECISION NOT NULL,
    latency_ms BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS chatbot_usage_created_at ON chatbot_usage (created_at);
