-- name: CreateUserPopup :exec
INSERT INTO user_popups (id, title, content, user_id, created_by_user_id, created_at)
VALUES (@id, @title, @content, @user_id, @created_by_user_id, @created_at);

-- With the name of the user it's for, null for everyone, and how many closed it.
-- name: GetUserPopups :many
SELECT sqlc.embed(user_popups), users.display_name, users.discord_username,
    (SELECT COUNT(*) FROM user_popup_reads WHERE user_popup_reads.popup_id = user_popups.id) AS reads
FROM user_popups
LEFT JOIN users ON users.id = user_popups.user_id
ORDER BY user_popups.created_at DESC;

-- What the user hasn't closed yet, oldest first. New users don't get what was
-- sent to everyone before they joined.
-- name: GetUnreadUserPopups :many
SELECT user_popups.* FROM user_popups
JOIN users ON users.id = @user_id
WHERE (user_popups.user_id = users.id OR (user_popups.user_id IS NULL AND user_popups.created_at >= users.created_at))
    AND NOT EXISTS (
        SELECT 1 FROM user_popup_reads
        WHERE user_popup_reads.popup_id = user_popups.id AND user_popup_reads.user_id = users.id
    )
ORDER BY user_popups.created_at;

-- Only for popups the user gets.
-- name: ReadUserPopup :exec
INSERT INTO user_popup_reads (popup_id, user_id, read_at)
SELECT user_popups.id, sqlc.arg(reader_user_id)::text, sqlc.arg(read_at)::timestamp FROM user_popups
WHERE user_popups.id = @popup_id
    AND (user_popups.user_id IS NULL OR user_popups.user_id = sqlc.arg(reader_user_id)::text)
ON CONFLICT DO NOTHING;

-- name: DeleteUserPopup :execrows
DELETE FROM user_popups WHERE id = $1;
