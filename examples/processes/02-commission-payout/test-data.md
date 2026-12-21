# Test Data

## OK case

A well-specified commission payout request with a clear business reason and a significant amount:

```json
{
  "reason": "I closed a deal worth 1,000,000 USD with a profit of 100,000 USD for the client John Smith.",
  "amount": 1000000
}
```

## NOT OK case

A vague reason with a small amount — the AI pre-check should reject this:

```json
{
  "reason": "Because I deserve it.",
  "amount": 10000
}
```
