# Database Schema

The database name used for the assignment is `assignment`.

## users

- `id` UUID primary key
- `name` VARCHAR(100)
- `email` VARCHAR(100), unique
- `created_at` TIMESTAMP

## stocks

- `id` UUID primary key
- `symbol` VARCHAR(20), unique
- `company_name` VARCHAR(100)
- `created_at` TIMESTAMP

## reward_events

- `id` UUID primary key
- `user_id` UUID, references `users(id)`
- `stock_id` UUID, references `stocks(id)`
- `quantity` NUMERIC(18,6)
- `rewarded_at` TIMESTAMP
- `created_at` TIMESTAMP

## stock_prices

- `id` UUID primary key
- `stock_id` UUID, references `stocks(id)`
- `price` NUMERIC(18,4)
- `fetched_at` TIMESTAMP

## ledger_entries

- `id` UUID primary key
- `reward_id` UUID, references `reward_events(id)`
- `account` VARCHAR(50)
- `amount` NUMERIC(18,4)
- `entry_type` VARCHAR(20)
- `created_at` TIMESTAMP

Each reward event gets three ledger entries: stock asset, cash, and brokerage.
