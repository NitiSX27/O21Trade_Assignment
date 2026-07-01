-- users used by the Postman collection
INSERT INTO users (id, name, email) VALUES 
('550e8400-e29b-41d4-a716-446655440000', 'John Doe', 'john@example.com'),
('b49e173e-32e6-42fa-b72e-d89304c0d024', 'Jane Smith', 'jane@example.com')
ON CONFLICT (email) DO NOTHING;

-- stocks available for rewards
INSERT INTO stocks (id, symbol, company_name) VALUES 
('a3c4a2a2-8b3c-4b6c-a1d2-3c4d5e6f7a8b', 'RELIANCE', 'Reliance Industries Limited'),
('f47ac10b-58cc-4372-a567-0e02b2c3d479', 'TCS', 'Tata Consultancy Services'),
('c23a5b6c-7d8e-9f0a-1b2c-3d4e5f6a7b8c', 'INFY', 'Infosys Limited')
ON CONFLICT (symbol) DO NOTHING;

-- starting prices for reference
INSERT INTO stock_prices (stock_id, price) VALUES 
('a3c4a2a2-8b3c-4b6c-a1d2-3c4d5e6f7a8b', 2800.50),
('f47ac10b-58cc-4372-a567-0e02b2c3d479', 4100.20),
('c23a5b6c-7d8e-9f0a-1b2c-3d4e5f6a7b8c', 1650.00);

-- insert some past rewards
INSERT INTO reward_events (id, user_id, stock_id, quantity, rewarded_at) VALUES
('11111111-aaaa-4aaa-8aaa-111111111111', '550e8400-e29b-41d4-a716-446655440000', 'a3c4a2a2-8b3c-4b6c-a1d2-3c4d5e6f7a8b', 5.5, CURRENT_TIMESTAMP - INTERVAL '2 days'),
('22222222-bbbb-4bbb-8bbb-222222222222', '550e8400-e29b-41d4-a716-446655440000', 'f47ac10b-58cc-4372-a567-0e02b2c3d479', 2.0, CURRENT_TIMESTAMP - INTERVAL '1 day'),
('33333333-cccc-4ccc-8ccc-333333333333', 'b49e173e-32e6-42fa-b72e-d89304c0d024', 'c23a5b6c-7d8e-9f0a-1b2c-3d4e5f6a7b8c', 10.0, CURRENT_TIMESTAMP - INTERVAL '3 days')
ON CONFLICT (id) DO NOTHING;

-- add ledger entries for any rewards that do not have them yet
INSERT INTO ledger_entries (reward_id, account, amount, entry_type)
SELECT id, 'STOCK_ASSET', 1000, 'DEBIT'
FROM reward_events r
WHERE NOT EXISTS (
    SELECT 1 FROM ledger_entries l
    WHERE l.reward_id = r.id AND l.account = 'STOCK_ASSET'
);

INSERT INTO ledger_entries (reward_id, account, amount, entry_type)
SELECT id, 'CASH', 1000, 'CREDIT'
FROM reward_events r
WHERE NOT EXISTS (
    SELECT 1 FROM ledger_entries l
    WHERE l.reward_id = r.id AND l.account = 'CASH'
);

INSERT INTO ledger_entries (reward_id, account, amount, entry_type)
SELECT id, 'BROKERAGE', 20, 'DEBIT'
FROM reward_events r
WHERE NOT EXISTS (
    SELECT 1 FROM ledger_entries l
    WHERE l.reward_id = r.id AND l.account = 'BROKERAGE'
);
