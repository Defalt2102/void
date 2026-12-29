ALTER TABLE chatbot_memories DROP COLUMN IF EXISTS expires_at;
DROP TABLE IF EXISTS chatbot_plans;
DROP TABLE IF EXISTS chatbot_people;
ALTER TABLE chatbot_guilds DROP COLUMN IF EXISTS state;
