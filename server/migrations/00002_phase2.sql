-- +goose Up
ALTER TABLE users
  ADD COLUMN last_active_at timestamptz NOT NULL DEFAULT now();

CREATE INDEX users_discovery_active_idx ON users(status, last_active_at DESC);

ALTER TABLE vip_daily_usage
  ADD COLUMN wechat_granted integer NOT NULL DEFAULT 0 CHECK(wechat_granted >= 0),
  ADD COLUMN chat_granted integer NOT NULL DEFAULT 0 CHECK(chat_granted >= 0),
  ADD COLUMN video_granted integer NOT NULL DEFAULT 0 CHECK(video_granted >= 0);

CREATE INDEX moment_likes_moment_idx ON moment_likes(moment_id, created_at DESC);
CREATE INDEX profile_visits_owner_idx ON profile_visits(user_id, last_visited_at DESC);
CREATE INDEX follows_user_idx ON follows(user_id, created_at DESC);
CREATE INDEX follows_target_idx ON follows(target_user_id, created_at DESC);

-- +goose Down
DROP INDEX IF EXISTS follows_target_idx;
DROP INDEX IF EXISTS follows_user_idx;
DROP INDEX IF EXISTS profile_visits_owner_idx;
DROP INDEX IF EXISTS moment_likes_moment_idx;

ALTER TABLE vip_daily_usage
  DROP COLUMN IF EXISTS video_granted,
  DROP COLUMN IF EXISTS chat_granted,
  DROP COLUMN IF EXISTS wechat_granted;

DROP INDEX IF EXISTS users_discovery_active_idx;

ALTER TABLE users
  DROP COLUMN IF EXISTS last_active_at;
