-- +goose Up
CREATE TABLE users (
  id bigserial PRIMARY KEY,
  phone varchar(20) NOT NULL UNIQUE,
  password_hash text NOT NULL,
  status varchar(16) NOT NULL DEFAULT 'active' CHECK(status IN ('active','disabled','deleted')),
  token_version integer NOT NULL DEFAULT 1,
  last_login_at timestamptz,
  last_ip inet,
  ip_region text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE users IS '觅聊一期 users';
CREATE TABLE user_profiles (
  user_id bigint PRIMARY KEY REFERENCES users(id),
  avatar text NOT NULL DEFAULT '',
  nickname varchar(6) NOT NULL DEFAULT '',
  sex varchar(8) CHECK(sex IN ('male','female')),
  birthday date,
  province text NOT NULL DEFAULT '',
  city text NOT NULL DEFAULT '',
  height_cm integer CHECK(height_cm BETWEEN 100 AND 250),
  occupation text NOT NULL DEFAULT '',
  relationship varchar(16) NOT NULL DEFAULT 'secret' CHECK(relationship IN ('single','secret')),
  signature varchar(200) NOT NULL DEFAULT '',
  portrait_tags jsonb NOT NULL DEFAULT '[]',
  onboarding_step smallint NOT NULL DEFAULT 0 CHECK(onboarding_step BETWEEN 0 AND 2),
  wechat text NOT NULL DEFAULT '',
  is_real_person_verified boolean NOT NULL DEFAULT false,
  is_album_verified boolean NOT NULL DEFAULT false,
  is_video_verified boolean NOT NULL DEFAULT false,
  hide_distance boolean NOT NULL DEFAULT false,
  hide_locations boolean NOT NULL DEFAULT false,
  invisible_visit boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE user_profiles IS '觅聊一期 user_profiles';
CREATE TABLE user_devices (
  id bigserial PRIMARY KEY,
  user_id bigint NOT NULL REFERENCES users(id),
  device_id varchar(128) NOT NULL,
  push_token text NOT NULL DEFAULT '',
  platform text NOT NULL DEFAULT 'harmonyos' CHECK(platform='harmonyos'),
  last_active_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE(user_id,device_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE user_devices IS '觅聊一期 user_devices';
CREATE TABLE admin_roles (
  id bigserial PRIMARY KEY,
  name varchar(64) NOT NULL UNIQUE,
  permissions jsonb NOT NULL DEFAULT '[]',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE admin_roles IS '觅聊一期 admin_roles';
CREATE TABLE admin_users (
  id bigserial PRIMARY KEY,
  username varchar(64) NOT NULL UNIQUE,
  password_hash text NOT NULL,
  role_id bigint NOT NULL REFERENCES admin_roles(id),
  status varchar(16) NOT NULL DEFAULT 'active' CHECK(status IN ('active','disabled')),
  token_version integer NOT NULL DEFAULT 1,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE admin_users IS '觅聊一期 admin_users';
CREATE TABLE banned_devices (
  device_id varchar(128) PRIMARY KEY,
  reason text NOT NULL,
  admin_id bigint REFERENCES admin_users(id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE banned_devices IS '觅聊一期 banned_devices';
CREATE TABLE user_verifications (
  id bigserial PRIMARY KEY,
  user_id bigint NOT NULL REFERENCES users(id),
  kind varchar(16) NOT NULL CHECK(kind IN ('real_person','album','video')),
  status varchar(16) NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','approved','rejected','revoked')),
  provider_reference text NOT NULL DEFAULT '',
  evidence_key text NOT NULL DEFAULT '',
  score numeric(5,2),
  reason text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE user_verifications IS '觅聊一期 user_verifications';
CREATE TABLE user_photos (
  id bigserial PRIMARY KEY,
  user_id bigint NOT NULL REFERENCES users(id),
  object_key text NOT NULL,
  is_face_matched boolean NOT NULL DEFAULT false,
  face_score numeric(5,2),
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE user_photos IS '觅聊一期 user_photos';
CREATE TABLE user_videos (
  id bigserial PRIMARY KEY,
  user_id bigint NOT NULL REFERENCES users(id),
  object_key text NOT NULL,
  cover_key text NOT NULL DEFAULT '',
  size_bytes bigint NOT NULL CHECK(size_bytes>0),
  status varchar(16) NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','approved','rejected')),
  review_reason text NOT NULL DEFAULT '',
  reviewed_by bigint REFERENCES admin_users(id),
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE user_videos IS '觅聊一期 user_videos';
CREATE TABLE user_locations (
  id bigserial PRIMARY KEY,
  user_id bigint NOT NULL REFERENCES users(id),
  latitude numeric(10,7) NOT NULL CHECK(latitude BETWEEN -90 AND 90),
  longitude numeric(10,7) NOT NULL CHECK(longitude BETWEEN -180 AND 180),
  city text NOT NULL,
  address text NOT NULL DEFAULT '',
  is_current boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE user_locations IS '觅聊一期 user_locations';
CREATE TABLE moments (
  id bigserial PRIMARY KEY,
  user_id bigint NOT NULL REFERENCES users(id),
  kind varchar(8) NOT NULL CHECK(kind IN ('text','image','video')),
  content text NOT NULL DEFAULT '',
  media_keys jsonb NOT NULL DEFAULT '[]' CHECK(jsonb_typeof(media_keys)='array' AND jsonb_array_length(media_keys)<=9),
  cover_key text NOT NULL DEFAULT '',
  city text NOT NULL DEFAULT '',
  ip_region text NOT NULL DEFAULT '',
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE moments IS '觅聊一期 moments';
CREATE TABLE moment_likes (
  id bigserial PRIMARY KEY,
  moment_id bigint NOT NULL REFERENCES moments(id),
  user_id bigint NOT NULL REFERENCES users(id),
  is_read boolean NOT NULL DEFAULT false,
  UNIQUE(moment_id,user_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE moment_likes IS '觅聊一期 moment_likes';
CREATE TABLE invitations (
  id bigserial PRIMARY KEY,
  user_id bigint NOT NULL REFERENCES users(id),
  scene varchar(16) NOT NULL CHECK(scene IN ('travel','karaoke','tea','movie','game')),
  origin_city text NOT NULL,
  destination_city text NOT NULL,
  starts_on date NOT NULL,
  ends_on date NOT NULL CHECK(ends_on>=starts_on),
  plan text NOT NULL,
  poi_name text NOT NULL DEFAULT '',
  latitude numeric(10,7) CHECK(latitude BETWEEN -90 AND 90),
  longitude numeric(10,7) CHECK(longitude BETWEEN -180 AND 180),
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE invitations IS '觅聊一期 invitations';
CREATE TABLE vip_tier_configs (
  tier varchar(8) PRIMARY KEY CHECK(tier IN ('vip','svip')),
  wechat_quota integer NOT NULL CHECK(wechat_quota>=0),
  chat_quota integer NOT NULL CHECK(chat_quota>=0),
  video_quota integer NOT NULL CHECK(video_quota>=0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE vip_tier_configs IS '觅聊一期 vip_tier_configs';
CREATE TABLE vip_products (
  id bigserial PRIMARY KEY,
  tier varchar(8) NOT NULL REFERENCES vip_tier_configs(tier),
  name text NOT NULL,
  price_fen bigint NOT NULL CHECK(price_fen>0),
  months integer NOT NULL DEFAULT 1 CHECK(months>=0),
  is_permanent boolean NOT NULL DEFAULT false,
  pay_quantity bigint NOT NULL DEFAULT 0 CHECK(pay_quantity>=0),
  huawei_product_id text NOT NULL UNIQUE,
  enabled boolean NOT NULL DEFAULT true,
  CHECK(is_permanent OR months>0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE vip_products IS '觅聊一期 vip_products';
CREATE TABLE orders (
  id bigserial PRIMARY KEY,
  order_no varchar(64) NOT NULL UNIQUE,
  user_id bigint NOT NULL REFERENCES users(id),
  product_id bigint NOT NULL REFERENCES vip_products(id),
  channel varchar(16) NOT NULL CHECK(channel IN ('huawei_iap','alipay')),
  status varchar(16) NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','paid','closed','refunded')),
  price_fen bigint NOT NULL CHECK(price_fen>0),
  tier varchar(8) NOT NULL REFERENCES vip_tier_configs(tier),
  months integer NOT NULL CHECK(months>=0),
  is_permanent boolean NOT NULL DEFAULT false,
  product_snapshot jsonb NOT NULL DEFAULT '{}',
  transaction_no text UNIQUE,
  purchase_token_hash text UNIQUE,
  paid_at timestamptz,
  CHECK(status<>'paid' OR (transaction_no IS NOT NULL AND transaction_no<>'' AND paid_at IS NOT NULL)),
  CHECK(is_permanent OR months>0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE orders IS '觅聊一期 orders';
CREATE TABLE user_memberships (
  id bigserial PRIMARY KEY,
  user_id bigint NOT NULL REFERENCES users(id),
  tier varchar(8) NOT NULL REFERENCES vip_tier_configs(tier),
  expires_at timestamptz,
  is_permanent boolean NOT NULL DEFAULT false,
  UNIQUE(user_id,tier),
  CHECK(is_permanent OR expires_at IS NOT NULL),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE user_memberships IS '觅聊一期 user_memberships';
CREATE TABLE vip_daily_usage (
  id bigserial PRIMARY KEY,
  user_id bigint NOT NULL REFERENCES users(id),
  usage_date date NOT NULL DEFAULT ((now() AT TIME ZONE 'Asia/Shanghai')::date),
  wechat_used integer NOT NULL DEFAULT 0 CHECK(wechat_used>=0),
  chat_used integer NOT NULL DEFAULT 0 CHECK(chat_used>=0),
  video_used integer NOT NULL DEFAULT 0 CHECK(video_used>=0),
  female_chat_used integer NOT NULL DEFAULT 0 CHECK(female_chat_used BETWEEN 0 AND 5),
  UNIQUE(user_id,usage_date),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE vip_daily_usage IS '觅聊一期 vip_daily_usage';
CREATE TABLE vip_usage_records (
  id bigserial PRIMARY KEY,
  user_id bigint NOT NULL REFERENCES users(id),
  target_user_id bigint NOT NULL REFERENCES users(id),
  action varchar(8) NOT NULL CHECK(action IN ('wechat','chat','video')),
  resource_id bigint,
  usage_date date NOT NULL DEFAULT ((now() AT TIME ZONE 'Asia/Shanghai')::date),
  refunded boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE vip_usage_records IS '觅聊一期 vip_usage_records';
CREATE TABLE wechat_unlocks (
  id bigserial PRIMARY KEY,
  user_id bigint NOT NULL REFERENCES users(id),
  target_user_id bigint NOT NULL REFERENCES users(id),
  UNIQUE(user_id,target_user_id),
  CHECK(user_id<>target_user_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE wechat_unlocks IS '觅聊一期 wechat_unlocks';
CREATE TABLE im_conversations (
  id bigserial PRIMARY KEY,
  user_id bigint NOT NULL REFERENCES users(id),
  peer_user_id bigint NOT NULL REFERENCES users(id),
  last_message_id bigint,
  last_read_message_id bigint,
  unread_count integer NOT NULL DEFAULT 0 CHECK(unread_count>=0),
  deleted_at timestamptz,
  UNIQUE(user_id,peer_user_id),
  CHECK(user_id<>peer_user_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE im_conversations IS '觅聊一期 im_conversations';
CREATE TABLE im_messages (
  id bigserial PRIMARY KEY,
  conv_id text NOT NULL,
  from_user_id bigint NOT NULL REFERENCES users(id),
  to_user_id bigint NOT NULL REFERENCES users(id),
  client_msg_id varchar(64) NOT NULL,
  msg_type varchar(8) NOT NULL DEFAULT 'text' CHECK(msg_type='text'),
  content text NOT NULL,
  UNIQUE(from_user_id,client_msg_id),
  CHECK(from_user_id<>to_user_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE im_messages IS '觅聊一期 im_messages';
CREATE TABLE blacklist (
  id bigserial PRIMARY KEY,
  user_id bigint NOT NULL REFERENCES users(id),
  target_user_id bigint NOT NULL REFERENCES users(id),
  UNIQUE(user_id,target_user_id),
  CHECK(user_id<>target_user_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE blacklist IS '觅聊一期 blacklist';
CREATE TABLE reports (
  id bigserial PRIMARY KEY,
  user_id bigint NOT NULL REFERENCES users(id),
  target_user_id bigint NOT NULL REFERENCES users(id),
  resource_type varchar(16) NOT NULL CHECK(resource_type IN ('user','moment','video','invitation','message','wechat')),
  resource_id bigint,
  content text NOT NULL,
  evidence_keys jsonb NOT NULL DEFAULT '[]',
  status varchar(16) NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','handled','rejected')),
  resolution text NOT NULL DEFAULT '',
  handled_by bigint REFERENCES admin_users(id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE reports IS '觅聊一期 reports';
CREATE TABLE follows (
  id bigserial PRIMARY KEY,
  user_id bigint NOT NULL REFERENCES users(id),
  target_user_id bigint NOT NULL REFERENCES users(id),
  UNIQUE(user_id,target_user_id),
  CHECK(user_id<>target_user_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE follows IS '觅聊一期 follows';
CREATE TABLE profile_visits (
  id bigserial PRIMARY KEY,
  user_id bigint NOT NULL REFERENCES users(id),
  visitor_user_id bigint NOT NULL REFERENCES users(id),
  visit_count bigint NOT NULL DEFAULT 1 CHECK(visit_count>0),
  last_visited_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE(user_id,visitor_user_id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE profile_visits IS '觅聊一期 profile_visits';
CREATE TABLE sys_configs (
  key varchar(128) PRIMARY KEY,
  value jsonb NOT NULL,
  description text NOT NULL,
  is_public boolean NOT NULL DEFAULT false,
  revision bigint NOT NULL DEFAULT 1,
  updated_by bigint REFERENCES admin_users(id),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE sys_configs IS '觅聊一期 sys_configs';
CREATE TABLE tourism_news (
  id bigserial PRIMARY KEY,
  title text NOT NULL,
  cover_key text NOT NULL DEFAULT '',
  content text NOT NULL,
  published boolean NOT NULL DEFAULT false,
  author_id bigint REFERENCES admin_users(id),
  deleted_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE tourism_news IS '觅聊一期 tourism_news';
CREATE TABLE system_notifications (
  id bigserial PRIMARY KEY,
  user_id bigint NOT NULL REFERENCES users(id),
  title text NOT NULL,
  content text NOT NULL,
  is_read boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE system_notifications IS '觅聊一期 system_notifications';
CREATE TABLE admin_audit_logs (
  id bigserial PRIMARY KEY,
  admin_id bigint REFERENCES admin_users(id),
  action text NOT NULL,
  resource text NOT NULL,
  detail jsonb NOT NULL DEFAULT '{}',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE admin_audit_logs IS '觅聊一期 admin_audit_logs';
CREATE UNIQUE INDEX user_locations_current ON user_locations(user_id) WHERE is_current;
CREATE INDEX user_locations_history ON user_locations(user_id, created_at DESC);
CREATE INDEX user_devices_device ON user_devices(device_id);
CREATE INDEX moments_feed ON moments(city, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX invitations_scene ON invitations(scene, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX im_messages_history ON im_messages(conv_id, id DESC);
CREATE INDEX blacklist_reverse ON blacklist(target_user_id, user_id);
CREATE INDEX orders_user ON orders(user_id, created_at DESC);
CREATE INDEX vip_usage_user ON vip_usage_records(user_id, usage_date);
CREATE INDEX user_videos_review ON user_videos(status) WHERE deleted_at IS NULL;
INSERT INTO vip_tier_configs(tier,wechat_quota,chat_quota,video_quota) VALUES ('vip',10,10,10),('svip',30,30,30);
INSERT INTO sys_configs(key,value,description,is_public) VALUES ('app.vxAuthority','false'::jsonb,'解锁微信会员校验',true);
INSERT INTO sys_configs(key,value,description,is_public) VALUES ('app.chatAuthority','false'::jsonb,'发起聊天会员校验',true);
INSERT INTO sys_configs(key,value,description,is_public) VALUES ('app.videoAuthority','false'::jsonb,'视频会员校验',true);
INSERT INTO sys_configs(key,value,description,is_public) VALUES ('app.dynamicAuthority','false'::jsonb,'发布动态会员校验',true);
INSERT INTO sys_configs(key,value,description,is_public) VALUES ('app.filterAuthority','false'::jsonb,'高级筛选会员校验',true);
INSERT INTO sys_configs(key,value,description,is_public) VALUES ('app.visitorAuthority','false'::jsonb,'完整来访会员校验',true);
INSERT INTO sys_configs(key,value,description,is_public) VALUES ('app.harmonyAliPay','false'::jsonb,'支付宝切流',true);
INSERT INTO sys_configs(key,value,description,is_public) VALUES ('app.payChannel','"huawei_iap"'::jsonb,'支付渠道',true);
INSERT INTO sys_configs(key,value,description,is_public) VALUES ('sys.version','"1.0.0"'::jsonb,'客户端版本',true);
INSERT INTO sys_configs(key,value,description,is_public) VALUES ('app.keywordFiltering','""'::jsonb,'敏感词逗号分隔词库',false);
INSERT INTO sys_configs(key,value,description,is_public) VALUES ('app.user.score','80'::jsonb,'真人认证分数',false);
INSERT INTO sys_configs(key,value,description,is_public) VALUES ('app.videoFileSize','50'::jsonb,'视频上限MB',true);
INSERT INTO sys_configs(key,value,description,is_public) VALUES ('app.smsTemplate','{"signName": "", "templateCode": ""}'::jsonb,'短信签名模板',false);
INSERT INTO sys_configs(key,value,description,is_public) VALUES ('app.user.portrait','["旅行控", "电影迷", "美食家"]'::jsonb,'画像标签',true);
INSERT INTO sys_configs(key,value,description,is_public) VALUES ('app.user.occupation','["互联网/IT", "教育/培训", "自由职业"]'::jsonb,'职业字典',true);
INSERT INTO sys_configs(key,value,description,is_public) VALUES ('app.notice','"欢迎来到觅聊，请文明交友。"'::jsonb,'消息公告',true);
INSERT INTO sys_configs(key,value,description,is_public) VALUES ('sys.userAgreement','""'::jsonb,'用户许可协议内容或链接',true);
INSERT INTO sys_configs(key,value,description,is_public) VALUES ('sys.privacyPolicy','""'::jsonb,'隐私协议内容或链接',true);
INSERT INTO sys_configs(key,value,description,is_public) VALUES ('sys.icp','""'::jsonb,'ICP备案号',true);
INSERT INTO sys_configs(key,value,description,is_public) VALUES ('app.femaleWechatVerify','true'::jsonb,'女性微信绑定需真人认证',false);
INSERT INTO sys_configs(key,value,description,is_public) VALUES ('app.customerServiceUserId','0'::jsonb,'官方客服用户ID',true);

-- +goose Down
DROP TABLE admin_audit_logs;
DROP TABLE system_notifications;
DROP TABLE tourism_news;
DROP TABLE sys_configs;
DROP TABLE profile_visits;
DROP TABLE follows;
DROP TABLE reports;
DROP TABLE blacklist;
DROP TABLE im_messages;
DROP TABLE im_conversations;
DROP TABLE wechat_unlocks;
DROP TABLE vip_usage_records;
DROP TABLE vip_daily_usage;
DROP TABLE user_memberships;
DROP TABLE orders;
DROP TABLE vip_products;
DROP TABLE vip_tier_configs;
DROP TABLE invitations;
DROP TABLE moment_likes;
DROP TABLE moments;
DROP TABLE user_locations;
DROP TABLE user_videos;
DROP TABLE user_photos;
DROP TABLE user_verifications;
DROP TABLE banned_devices;
DROP TABLE admin_users;
DROP TABLE admin_roles;
DROP TABLE user_devices;
DROP TABLE user_profiles;
DROP TABLE users;
