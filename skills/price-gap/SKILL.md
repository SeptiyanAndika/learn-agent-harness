description: Our local price jumped or differs from the outside market price (stale or wrong price).

# Price gap

Find the columns for: our price, outside price, trades, accounts, and their times.

## Find cases
Compare every minute of our price with the minute before, and list each jump of more than 2%.
Also look for times when our price stopped while the outside price kept moving.
Report every case you find, including the ones you clear.

## Investigate each case
gap % = (our price - outside price) / outside price * 100
Compare the gap with the usual gap for this pair (the median for the window), not with zero.

1. Did the outside price move by about the same amount in the same minute?
2. In the 30 minutes before the jump, did our price stop changing while the outside price moved?
3. If so, when did that start and end, and how large was the gap?
4. Who bought or sold much more than others in that period? Did they trade back soon after?
5. Are those accounts new, or do they share a device? What did they gain in total?

## Decide
- cleared: the outside price moved the same way at the same time.
- suspicious: only our price was wrong, and a few accounts gained from it.
- needs_review: our price was wrong but nobody clearly gained, or outside prices are missing.

Name the accounts that gained in the reason. If you have the crypto_price tool, use it only for the current price.
A freeze and the jump that ends it are one case: report it once.
Use the pair and the minute of the jump as the subject, such as "BTC-IDR 2026-12-01 10:42".
If the price has not jumped back yet, use the minute it stopped.
