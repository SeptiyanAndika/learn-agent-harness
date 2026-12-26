description: Many deposits into one account in a short time (possible mule account).

# Rapid deposit

Find the columns for: account, transaction type, amount, status, sender, time.
Check which values the type and status columns really use.

## Find cases
1. Call run_rule with "rapid-deposit". It lists accounts with 10 or more successful deposits.
2. Then write your own query. Look for accounts with far more deposits than they normally get,
   even if that is fewer than 10.
Report every case you find, including the ones you clear.

## Investigate each case
1. How old is the account, and what type is it?
2. How many different senders? Are the amounts nearly identical?
3. Did most of the money leave soon after it arrived?
4. Is this normal for this account? Compare with earlier activity, if there is any.

## Decide
- suspicious: a new personal account, many senders, and money leaving quickly.
- cleared: a business or merchant account with varied amounts and no fast payout.
- needs_review: the signs disagree, or data is missing.

Use the account ID as the subject.
