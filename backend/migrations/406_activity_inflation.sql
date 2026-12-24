-- Keep principal even when the original code is deleted.
CREATE TABLE IF NOT EXISTS act_recharge_events (
 usage_id bigint PRIMARY KEY, user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 principal numeric(20,8) NOT NULL CHECK (principal>0), credited numeric(20,8) NOT NULL,
 online boolean NOT NULL, occurred_at timestamptz NOT NULL
);
CREATE INDEX IF NOT EXISTS act_recharge_user_time ON act_recharge_events(user_id,occurred_at);
CREATE INDEX IF NOT EXISTS act_recharge_time ON act_recharge_events(occurred_at);
CREATE TABLE IF NOT EXISTS act_inflation_adjustments (
 id bigserial PRIMARY KEY, campaign_id bigint NOT NULL REFERENCES act_campaigns(id),
 user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 actor_id bigint NOT NULL, chances bigint NOT NULL, amount numeric(20,8) NOT NULL,
 reason text NOT NULL, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS act_adjustments_campaign_user ON act_inflation_adjustments(campaign_id,user_id);
CREATE INDEX IF NOT EXISTS payment_recharge_lookup ON payment_orders(user_id,recharge_code) WHERE recharge_code<>'';
CREATE OR REPLACE FUNCTION act_capture_recharge() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 INSERT INTO act_recharge_events
 SELECT NEW.id,NEW.user_id,c.value-coalesce(o.bonus_amount,0),NEW.value,o.id IS NOT NULL,NEW.used_at
 FROM redeem_codes c LEFT JOIN LATERAL (SELECT id,bonus_amount FROM payment_orders WHERE user_id=NEW.user_id AND recharge_code=c.code AND recharge_code<>'' ORDER BY id DESC LIMIT 1) o ON true
 WHERE c.id=NEW.redeem_code_id AND c.type='balance' AND c.value>coalesce(o.bonus_amount,0);
 RETURN NEW;
END;
$$;
DROP TRIGGER IF EXISTS act_capture_usage ON redeem_code_usages;
CREATE TRIGGER act_capture_usage AFTER INSERT ON redeem_code_usages
FOR EACH ROW EXECUTE FUNCTION act_capture_recharge();
INSERT INTO act_recharge_events
SELECT u.id,u.user_id,c.value-coalesce(o.bonus_amount,0),u.value,o.id IS NOT NULL,u.used_at
FROM redeem_code_usages u JOIN redeem_codes c ON c.id=u.redeem_code_id
LEFT JOIN LATERAL (SELECT id,bonus_amount FROM payment_orders WHERE user_id=u.user_id AND recharge_code=c.code AND recharge_code<>'' ORDER BY id DESC LIMIT 1) o ON true
 WHERE c.type='balance' AND c.value>coalesce(o.bonus_amount,0) ON CONFLICT DO NOTHING;
