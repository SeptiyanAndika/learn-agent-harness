-- Run after seed.sql. All prices and trades are made up.
CREATE TABLE local_prices  (pair text, price numeric, at timestamptz, PRIMARY KEY (pair, at));
CREATE TABLE market_prices (pair text, price numeric, source text, at timestamptz, PRIMARY KEY (pair, at));
CREATE TABLE trades (trade_id bigserial PRIMARY KEY, acct_id text REFERENCES accounts, pair text,
  side text, price numeric, qty numeric, at timestamptz);

-- Outside price: jumps 3% at 10:10, then climbs another 4% from 10:30 to 10:41
INSERT INTO market_prices
  SELECT 'BTC-IDR', round(1600000000 * (1 + 0.0003 * sin(m)) * (CASE WHEN m >= 10 THEN 1.03 ELSE 1 END)
         * (1 + 0.04 * least(greatest(m - 29, 0), 12) / 12.0)), 'coinbase',
         '2026-12-01 10:00+00'::timestamptz + m * interval '1 minute'
  FROM generate_series(0, 59) m;

-- Our price: normally 0.5% higher, but frozen from 10:30 to 10:41
INSERT INTO local_prices
  SELECT pair, round(1.005 * price), at FROM market_prices;
UPDATE local_prices SET price = (SELECT price FROM local_prices WHERE at = '2026-12-01 10:29+00')
  WHERE at BETWEEN '2026-12-01 10:30+00' AND '2026-12-01 10:41+00';

-- Two new accounts on one device buy at the frozen price and sell after it recovers
INSERT INTO accounts VALUES
  ('T-901', 'personal', 'D-90', '2026-11-29 08:00+00'),
  ('T-902', 'personal', 'D-90', '2026-11-29 08:20+00');
INSERT INTO trades (acct_id, pair, side, price, qty, at)
  SELECT a, 'BTC-IDR', s, p.price, 0.5, p.at
  FROM (VALUES ('T-901','buy','10:39'), ('T-902','buy','10:40'), ('T-901','sell','10:43'), ('T-902','sell','10:44')) v(a, s, t)
  JOIN local_prices p ON p.at = ('2026-12-01 ' || t || '+00')::timestamptz;

-- Ordinary customers trade small amounts all hour
INSERT INTO trades (acct_id, pair, side, price, qty, at)
  SELECT 'N-' || m + 1, 'BTC-IDR', CASE WHEN m % 2 = 0 THEN 'buy' ELSE 'sell' END, price, 0.001, at
  FROM generate_series(0, 59) m JOIN local_prices ON at = '2026-12-01 10:00+00'::timestamptz + m * interval '1 minute';

GRANT SELECT ON local_prices, market_prices, trades TO fraud_agent;
