-- The Counting and Starboard plugins and templates are gone. Deleting the
-- instances also deletes what the plugins stored, and queues a deploy that
-- removes their commands. Flows that apps got from the templates stay.
DELETE FROM plugin_instances WHERE plugin_id IN ('counting', 'starboard');

DELETE FROM bundles WHERE id IN ('counting', 'starboard') AND owner_user_id IS NULL;
