description: Many outgoing payments from one account in a short time (possible card testing).

# Rapid payment

Find the columns for: account, transaction type, amount, status, receiver, time.
Check which values the type and status columns really use.

## Find cases
Look for accounts with 10 or more payment attempts in the window, including failed ones. Also look
for accounts with far more attempts than normal, even if that is fewer than 10.
Report every case you find, including the ones you clear.

## Investigate each case
1. What share of the attempts failed?
2. Are the amounts tiny or identical? How many different receivers?
3. How old is the account, and what type is it?
4. Did the same pattern happen before, for example last month?

## Decide
- suspicious: a new account, tiny amounts, mostly failed, many receivers.
- cleared: a regular batch such as payroll, with a matching earlier run.
- needs_review: the signs disagree, or data is missing.

Use the account ID as the subject.
