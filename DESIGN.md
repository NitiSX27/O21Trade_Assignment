# Design Notes

## Flow

The project is split into three simple parts:

- Handler: reads HTTP input and sends JSON output.
- Service: keeps the main reward and portfolio logic.
- Repository: runs PostgreSQL queries.

## Reward Creation

`POST /reward` first checks the user, stock, quantity, and timestamp. After that it creates:

- one row in `reward_events`
- one `STOCK_ASSET` ledger row
- one `CASH` ledger row
- one `BROKERAGE` ledger row

All of this is done inside a transaction. If one insert fails, the full reward insert is rolled back.

## Prices

`PriceService` returns mocked prices for `RELIANCE`, `TCS`, and `INFY`. It adds a small random change to make the value look like a live price.

## Edge Cases

- Wrong user id format returns `400`.
- Unknown user or stock returns `404`.
- Quantity must be greater than zero.
- INR output is formatted to 4 decimal places.
- Database uses `NUMERIC` for stock quantity and INR values.

## Scaling Notes

- Add indexes on `reward_events(user_id)` and `reward_events(rewarded_at)` if the table grows.
- Move price fetching to a background job if using a real stock price API.
- Add an external request id to avoid duplicate reward events from retries.
