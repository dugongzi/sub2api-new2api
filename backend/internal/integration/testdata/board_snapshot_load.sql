-- Isolated disposable database only. Apply migrations 404 and 405 first.
CREATE TABLE board_load_fixture_405 (id integer PRIMARY KEY);
INSERT INTO board_load_fixture_405 VALUES (405);
CREATE TABLE groups(id bigint primary key,platform text,status text,deleted_at timestamptz,name text,rate_multiplier numeric);
CREATE TABLE channels(id bigint primary key,status text,name text);
CREATE TABLE channel_groups(channel_id bigint,group_id bigint);
CREATE TABLE channel_monitors(id bigint primary key,provider text,monitor_mode text,group_id bigint,channel_id bigint,enabled bool,extra_headers jsonb,name text,primary_model text,extra_models jsonb,group_name text);
CREATE TABLE channel_monitor_histories(id bigint,monitor_id bigint,model text,status text,latency_ms int,checked_at timestamptz);
CREATE TABLE usage_logs(group_id bigint,channel_id bigint,requested_model text,model text,created_at timestamptz,first_token_ms bigint,image_count int,video_count int);
CREATE TABLE ops_error_logs(group_id bigint,requested_model text,model text,created_at timestamptz,status_code int,is_business_limited boolean,is_count_tokens boolean,upstream_status_code int,error_message text,error_body text);
INSERT INTO groups SELECT n,'openai','active',null,'Group '||n,1 FROM generate_series(1,200)n;
INSERT INTO channel_monitors SELECT n,'openai','passive',n,null,true,'{}','Traffic','m','[]','' FROM generate_series(1,200)n;
INSERT INTO channel_monitors SELECT n+200,'openai','active',null,null,true,jsonb_build_object('sub2api:managed_api_key_group_id',n::text),'Probe','m','[]','' FROM generate_series(1,200)n;
INSERT INTO channel_monitor_histories SELECT n,n+200,'m','operational',501,now()-interval '1 minute' FROM generate_series(1,200)n;
INSERT INTO usage_logs SELECT n%200+1,null,'m','m',now()-(n%2592000)*interval '1 second',500,0,0 FROM generate_series(1,10000000)n;
ANALYZE;
