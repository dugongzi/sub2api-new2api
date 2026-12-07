-- Per-activity NULL inherits the global minimum; an explicit zero disables the gate.
ALTER TABLE act_campaigns
    ADD COLUMN IF NOT EXISTS recharge_minimum numeric(20,8)
        CHECK (recharge_minimum >= 0);

CREATE TABLE IF NOT EXISTS act_recharge_policy (
    singleton boolean PRIMARY KEY CHECK (singleton),
    minimum numeric(20,8) NOT NULL CHECK (minimum >= 0),
    revision bigint NOT NULL DEFAULT 0
);
INSERT INTO act_recharge_policy (singleton, minimum)
VALUES (true, 0)
ON CONFLICT (singleton) DO NOTHING;
