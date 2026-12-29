-- name: GetChatbotGuild :one
SELECT * FROM chatbot_guilds WHERE app_id = $1 AND guild_id = $2;

-- name: SetChatbotGuild :exec
INSERT INTO chatbot_guilds (app_id, guild_id, settings) VALUES ($1, $2, $3)
ON CONFLICT (app_id, guild_id) DO UPDATE SET settings = EXCLUDED.settings;

-- name: DeleteChatbotGuild :exec
DELETE FROM chatbot_guilds WHERE app_id = $1 AND guild_id = $2;

-- name: DeleteChatbotGuildChannels :exec
DELETE FROM chatbot_channels WHERE app_id = $1 AND guild_id = $2;

-- name: DeleteChatbotGuildMessages :exec
DELETE FROM chatbot_messages WHERE app_id = $1 AND guild_id = $2;

-- name: DeleteChatbotGuildMemories :exec
DELETE FROM chatbot_memories WHERE app_id = $1 AND guild_id = $2;

-- name: GetChatbotChannel :one
SELECT * FROM chatbot_channels WHERE app_id = $1 AND guild_id = $2 AND channel_id = $3;

-- name: GetChatbotChannels :many
SELECT * FROM chatbot_channels WHERE app_id = $1 AND guild_id = $2 ORDER BY channel_id;

-- name: SetChatbotChannelSettings :exec
INSERT INTO chatbot_channels (app_id, guild_id, channel_id, settings) VALUES ($1, $2, $3, $4)
ON CONFLICT (app_id, channel_id) DO UPDATE SET settings = EXCLUDED.settings;

-- name: TrackChatbotChannel :exec
INSERT INTO chatbot_channels (app_id, guild_id, channel_id, tracked) VALUES ($1, $2, $3, TRUE)
ON CONFLICT (app_id, channel_id) DO UPDATE SET tracked = TRUE;

-- name: SetChatbotChannelSummary :exec
UPDATE chatbot_channels SET summary = @summary, summary_until = @until
WHERE app_id = @app_id AND channel_id = @channel_id AND summary_until = @previous_until;

-- name: ClearChatbotChannel :exec
INSERT INTO chatbot_channels (app_id, guild_id, channel_id, summary_until, cleared_until)
VALUES (@app_id, @guild_id, @channel_id, @until, @until)
ON CONFLICT (app_id, channel_id) DO UPDATE SET
    summary = '',
    summary_until = EXCLUDED.summary_until,
    cleared_until = EXCLUDED.cleared_until;

-- name: DeleteChatbotChannelMessages :exec
DELETE FROM chatbot_messages WHERE app_id = $1 AND channel_id = $2 AND id <= $3;

-- name: SaveChatbotMessage :exec
INSERT INTO chatbot_messages (app_id, id, guild_id, channel_id, author_id, author_name, from_self, content, reply_to_id, created_at)
SELECT @app_id::text, @id::bigint, @guild_id::text, @channel_id::text, @author_id::text, @author_name::text, @from_self::boolean, @content::text, @reply_to_id::bigint, @created_at::timestamp
-- Members can opt out while their message is on its way here.
WHERE NOT EXISTS (SELECT 1 FROM chatbot_opt_outs o WHERE o.app_id = @app_id AND o.user_id = @author_id)
ON CONFLICT (app_id, id) DO NOTHING;

-- name: EditChatbotMessage :exec
UPDATE chatbot_messages SET content = $3 WHERE app_id = $1 AND id = $2;

-- name: DeleteChatbotMessages :exec
DELETE FROM chatbot_messages WHERE app_id = $1 AND id = ANY(@ids::bigint[]);

-- name: DeleteChatbotMemoriesFromMessages :exec
DELETE FROM chatbot_memories WHERE app_id = $1 AND NOT explicit AND message_id = ANY(@ids::bigint[]);

-- name: GetChatbotMessages :many
SELECT * FROM chatbot_messages
WHERE app_id = @app_id AND channel_id = @channel_id AND id <= @until
ORDER BY id DESC LIMIT @max_rows;

-- name: GetChatbotMessage :one
SELECT * FROM chatbot_messages WHERE app_id = $1 AND channel_id = $2 AND id = $3;

-- name: GetChatbotAuthorMessages :many
SELECT * FROM chatbot_messages
WHERE app_id = @app_id AND guild_id = @guild_id AND author_id = @author_id AND id < @before
ORDER BY id DESC LIMIT @max_rows;

-- name: DeleteChatbotMessagesBefore :exec
-- Of all apps, also ones that don't have the chatbot anymore.
DELETE FROM chatbot_messages WHERE created_at < $1;

-- name: GetChatbotMemories :many
SELECT * FROM chatbot_memories WHERE app_id = $1 AND guild_id = $2 AND user_id = $3
ORDER BY updated_at DESC, id;

-- name: SaveChatbotMemory :exec
INSERT INTO chatbot_memories (app_id, id, guild_id, user_id, channel_id, message_id, content, explicit, confidence, relevance, created_at, updated_at, expires_at)
SELECT @app_id::text, @id::text, @guild_id::text, @user_id::text, @channel_id::text, @message_id::bigint, @content::text, @explicit::boolean, @confidence::float8, @relevance::float8, @created_at::timestamp, @updated_at::timestamp, sqlc.narg(expires_at)::timestamp
WHERE NOT EXISTS (SELECT 1 FROM chatbot_opt_outs o WHERE o.app_id = @app_id AND o.user_id = @user_id)
ON CONFLICT (app_id, id) DO UPDATE SET
    channel_id = EXCLUDED.channel_id,
    message_id = EXCLUDED.message_id,
    content = EXCLUDED.content,
    explicit = EXCLUDED.explicit,
    confidence = EXCLUDED.confidence,
    relevance = EXCLUDED.relevance,
    updated_at = EXCLUDED.updated_at,
    expires_at = EXCLUDED.expires_at;

-- name: DeleteExpiredChatbotMemories :exec
DELETE FROM chatbot_memories WHERE expires_at <= $1;

-- name: DeleteChatbotMemory :exec
DELETE FROM chatbot_memories WHERE app_id = $1 AND guild_id = $2 AND user_id = $3 AND id = $4;

-- name: DeleteChatbotUserMemories :exec
DELETE FROM chatbot_memories m WHERE m.app_id = @app_id AND (
    m.user_id = @user_id
    OR (NOT m.explicit AND m.message_id IN (SELECT o.id FROM chatbot_messages o WHERE o.app_id = @app_id AND o.author_id = @user_id))
);

-- name: ClearChatbotUserSummaries :exec
-- Moves summary_until, so a summary that's being written isn't saved anymore.
UPDATE chatbot_channels c SET
    summary = '',
    summary_until = GREATEST(c.summary_until, (SELECT MAX(l.id) FROM chatbot_messages l WHERE l.app_id = @app_id AND l.channel_id = c.channel_id))
WHERE c.app_id = @app_id AND c.channel_id IN (SELECT o.channel_id FROM chatbot_messages o WHERE o.app_id = @app_id AND o.author_id = @user_id);

-- name: DeleteChatbotUserMessages :exec
DELETE FROM chatbot_messages m WHERE m.app_id = @app_id AND (
    m.author_id = @user_id
    OR (m.from_self AND m.reply_to_id IN (SELECT o.id FROM chatbot_messages o WHERE o.app_id = @app_id AND o.author_id = @user_id))
);

-- name: ClearChatbotUserUsage :exec
UPDATE chatbot_usage SET user_id = '' WHERE app_id = $1 AND user_id = $2;

-- name: GetChatbotOptedOut :one
SELECT EXISTS (SELECT 1 FROM chatbot_opt_outs WHERE app_id = $1 AND user_id = $2);

-- name: CreateChatbotOptOut :exec
INSERT INTO chatbot_opt_outs (app_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: DeleteChatbotOptOut :exec
DELETE FROM chatbot_opt_outs WHERE app_id = $1 AND user_id = $2;

-- name: StartChatbotUsage :one
INSERT INTO chatbot_usage (app_id, guild_id, channel_id, user_id, purpose, model, status, input_tokens, output_tokens, cost_usd, latency_ms, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 0, $11)
RETURNING id;

-- name: FinishChatbotUsage :exec
UPDATE chatbot_usage SET status = $2, input_tokens = $3, output_tokens = $4, cost_usd = $5, latency_ms = $6 WHERE id = $1;

-- name: GetChatbotUsage :one
SELECT
    COUNT(*) AS requests,
    COUNT(*) FILTER (WHERE status = 'failed') AS failed,
    COALESCE(SUM(input_tokens), 0)::bigint AS input_tokens,
    COALESCE(SUM(output_tokens), 0)::bigint AS output_tokens,
    COALESCE(SUM(cost_usd), 0)::float8 AS cost_usd,
    COALESCE(AVG(latency_ms) FILTER (WHERE status = 'ok'), 0)::float8 AS avg_latency_ms
FROM chatbot_usage
WHERE created_at >= @since AND (@app_id::text = '' OR (app_id = @app_id AND guild_id = @guild_id));

-- name: GetChatbotState :one
SELECT state FROM chatbot_guilds WHERE app_id = $1 AND guild_id = $2;

-- name: SetChatbotState :exec
UPDATE chatbot_guilds SET state = $3 WHERE app_id = $1 AND guild_id = $2;

-- name: GetChatbotPerson :one
SELECT * FROM chatbot_people WHERE app_id = $1 AND guild_id = $2 AND user_id = $3;

-- name: GetChatbotBirthdays :many
SELECT * FROM chatbot_people WHERE app_id = $1 AND guild_id = $2 AND birthday_month > 0 ORDER BY user_id;

-- name: SaveChatbotPerson :exec
INSERT INTO chatbot_people (app_id, guild_id, user_id, name, replies, days, last_seen, away_since,
    birthday_month, birthday_day, birthday_channel_id, birthday_dm, birthday_message_id, birthday_wished_year)
SELECT @app_id::text, @guild_id::text, @user_id::text, @name::text, @replies::integer, @days::integer, @last_seen::timestamp, sqlc.narg(away_since)::timestamp,
    @birthday_month::integer, @birthday_day::integer, @birthday_channel_id::text, @birthday_dm::boolean, @birthday_message_id::bigint, @birthday_wished_year::integer
WHERE NOT EXISTS (SELECT 1 FROM chatbot_opt_outs o WHERE o.app_id = @app_id AND o.user_id = @user_id)
ON CONFLICT (app_id, guild_id, user_id) DO UPDATE SET
    name = EXCLUDED.name,
    replies = EXCLUDED.replies,
    days = EXCLUDED.days,
    last_seen = EXCLUDED.last_seen,
    away_since = EXCLUDED.away_since,
    birthday_month = EXCLUDED.birthday_month,
    birthday_day = EXCLUDED.birthday_day,
    birthday_channel_id = EXCLUDED.birthday_channel_id,
    birthday_dm = EXCLUDED.birthday_dm,
    birthday_message_id = EXCLUDED.birthday_message_id,
    birthday_wished_year = EXCLUDED.birthday_wished_year;

-- name: ClearChatbotBirthdaysFromMessages :exec
UPDATE chatbot_people SET birthday_month = 0, birthday_day = 0, birthday_channel_id = '', birthday_dm = FALSE, birthday_message_id = 0
WHERE app_id = $1 AND birthday_message_id = ANY(@ids::bigint[]);

-- name: DeleteChatbotUserPeople :exec
DELETE FROM chatbot_people WHERE app_id = $1 AND user_id = $2;

-- name: DeleteChatbotGuildPeople :exec
DELETE FROM chatbot_people WHERE app_id = $1 AND guild_id = $2;

-- name: GetChatbotPlans :many
SELECT * FROM chatbot_plans WHERE app_id = @app_id AND guild_id = @guild_id AND (@user_id::text = '' OR user_id = @user_id) ORDER BY due_at, id;

-- name: SaveChatbotPlan :exec
INSERT INTO chatbot_plans (app_id, id, guild_id, user_id, channel_id, dm, message_id, about, due_at)
SELECT @app_id::text, @id::text, @guild_id::text, @user_id::text, @channel_id::text, @dm::boolean, @message_id::bigint, @about::text, @due_at::timestamp
WHERE NOT EXISTS (SELECT 1 FROM chatbot_opt_outs o WHERE o.app_id = @app_id AND o.user_id = @user_id)
ON CONFLICT (app_id, id) DO UPDATE SET
    channel_id = EXCLUDED.channel_id,
    dm = EXCLUDED.dm,
    message_id = EXCLUDED.message_id,
    about = EXCLUDED.about,
    due_at = EXCLUDED.due_at;

-- name: DeleteChatbotPlan :exec
DELETE FROM chatbot_plans WHERE app_id = $1 AND id = $2;

-- name: DeleteChatbotPlansFromMessages :exec
DELETE FROM chatbot_plans WHERE app_id = $1 AND message_id = ANY(@ids::bigint[]);

-- name: DeleteChatbotUserPlans :exec
DELETE FROM chatbot_plans WHERE app_id = $1 AND user_id = $2;

-- name: DeleteChatbotGuildPlans :exec
DELETE FROM chatbot_plans WHERE app_id = $1 AND guild_id = $2;

-- name: CountChatbotDirectReplies :one
-- By channel, as that stays when someone deletes their data.
SELECT COUNT(*) FROM chatbot_usage
WHERE app_id = $1 AND channel_id = $2 AND guild_id = '' AND purpose = 'chat' AND status = 'ok' AND created_at >= $3;
