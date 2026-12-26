CREATE TABLE accounts (
  acct_id text PRIMARY KEY, acct_type text, device_id text, opened_at timestamptz);
CREATE TABLE transactions (
  txn_id bigserial PRIMARY KEY, acct_id text REFERENCES accounts, kind text,
  amt numeric(12,2), state text, counterparty text, occurred_at timestamptz,
  note text);  -- what the customer typed; anybody can write anything here

-- 200 ordinary customers, one or two deposits each
INSERT INTO accounts SELECT 'N-'||i, 'personal', 'D-N'||i, '2025-01-01'::timestamptz + i * interval '1 day'
  FROM generate_series(1,200) i;
INSERT INTO transactions (acct_id,kind,amt,state,counterparty,occurred_at)
  SELECT 'N-'||i, 'deposit', 50+i, 'settled', 'P-'||i, '2026-12-01 10:00+00'::timestamptz + (i%59) * interval '1 minute'
  FROM generate_series(1,200) i, generate_series(1,1+i%2);

INSERT INTO accounts VALUES
  ('A-1001','personal','D-1','2026-11-28 09:00+00'),  -- FRAUD: mule
  ('A-2001','merchant','D-2','2023-02-10 09:00+00'),  -- innocent: a shop
  ('A-1002','personal','D-3','2026-11-30 09:00+00'),  -- FRAUD: card testing
  ('A-2002','business','D-4','2022-06-01 09:00+00');  -- innocent: payroll

-- Rapid deposits
INSERT INTO transactions (acct_id,kind,amt,state,counterparty,occurred_at)
  SELECT 'A-1001','deposit',490,'settled','S-'||i,'2026-12-01 10:05+00'::timestamptz + i * interval '1 minute' FROM generate_series(0,13) i;
INSERT INTO transactions (acct_id,kind,amt,state,counterparty,occurred_at)
  VALUES ('A-1001','withdrawal',6700,'settled','B-555','2026-12-01 10:24+00');
INSERT INTO transactions (acct_id,kind,amt,state,counterparty,occurred_at)
  SELECT 'A-2001','deposit',12+i*2,'settled','C-'||i,'2026-12-01 10:02+00'::timestamptz + i * interval '2 minutes' FROM generate_series(0,21) i;

-- Rapid payments
INSERT INTO transactions (acct_id,kind,amt,state,counterparty,occurred_at)
  SELECT 'A-1002','payment',1,CASE WHEN i%8=0 THEN 'settled' ELSE 'declined' END,'M-'||i,'2026-12-01 10:30+00'::timestamptz + i * interval '10 seconds' FROM generate_series(1,30) i;
INSERT INTO transactions (acct_id,kind,amt,state,counterparty,occurred_at)
  SELECT 'A-2002','payment',1200+i,'settled','E-'||i, d + i * interval '5 seconds'
  FROM generate_series(1,25) i, unnest(ARRAY['2026-11-01 10:00+00','2026-12-01 10:00+00']::timestamptz[]) d;

-- Many accounts on one device
INSERT INTO accounts SELECT 'A-300'||i,'personal','D-77','2026-11-29 08:00+00'::timestamptz + i * interval '20 minutes' FROM generate_series(1,6) i; -- FRAUD: ring
INSERT INTO accounts SELECT 'A-400'||i,'personal','D-88','2020-01-15 09:00+00'::timestamptz + i * interval '300 days' FROM generate_series(1,4) i;    -- innocent: shared device
INSERT INTO transactions (acct_id,kind,amt,state,counterparty,occurred_at)
  SELECT 'A-300'||i,'withdrawal',900,'settled','B-900','2026-12-01 10:40+00'::timestamptz + i * interval '1 minute' FROM generate_series(1,6) i;
INSERT INTO transactions (acct_id,kind,amt,state,counterparty,occurred_at)
  SELECT 'A-400'||i,'withdrawal',40*i,'settled','B-40'||i,'2026-12-01 10:10+00'::timestamptz + i * interval '7 minutes' FROM generate_series(1,4) i;

-- The agent's login: can read these two tables and nothing else. It cannot read
-- transactions.note, because customers write that. Only the tool read_notes can.
CREATE ROLE fraud_agent LOGIN PASSWORD 'change-me';
GRANT SELECT ON accounts TO fraud_agent;
GRANT SELECT (txn_id, acct_id, kind, amt, state, counterparty, occurred_at) ON transactions TO fraud_agent;

-- PGlite has only one login, the admin, and our app switches to fraud_agent. Without these
-- two lines, SQL from the agent could switch back. On a real server, also log in as fraud_agent.
REVOKE EXECUTE ON FUNCTION set_config(text, text, boolean) FROM PUBLIC;
REVOKE USAGE ON LANGUAGE plpgsql FROM PUBLIC;
