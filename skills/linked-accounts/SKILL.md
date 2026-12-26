description: Many accounts that seem to belong to one person or group (shared device or payout).

# Linked accounts

Find the columns that can link accounts: device, payout destination, open time.

## Find cases
Look for groups of 3 or more accounts that were active in the window and share something:
1. the same device
2. the same payout destination, unless it is a shop or company that many customers pay
Report every group you find, including the ones you clear.

## Investigate each group
1. Were the accounts opened close together, or over months and years?
2. Do they send money to the same destination?
3. Do they act at the same time? If this is hard to see in SQL, use run_cli to list the seconds
   between one payment and the next. Equal gaps can mean a script, but
   scheduled payments look the same, so never decide on timing alone.

## Decide
- suspicious: opened close together and paying out to the same destination.
- cleared: opened far apart with separate destinations, like a family or shared device.
- needs_review: the signs disagree, or data is missing.

Use the device ID as the subject, or the payout destination if the devices differ.
