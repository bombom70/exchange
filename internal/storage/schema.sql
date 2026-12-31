CREATE TABLE IF NOT EXISTS Currencies (
    id INTEGER PRIMARY KEY,
    code VARCHAR(255) UNIQUE NOT NULL,
    full_name VARCHAR(255) NOT NULL,
    sign VARCHAR(255) NOT NULL
);

CREATE TABLE IF NOT EXISTS ExchangeRates (
    id INTEGER PRIMARY KEY,
    base_currency_id INTEGER NOT NULL,
    target_currency_id INTEGER NOT NULL,
    rate DECIMAL(20, 18) NOT NULL,
    FOREIGN KEY (base_currency_id) REFERENCES Currencies(id),
    FOREIGN KEY (target_currency_id) REFERENCES Currencies(id),
    UNIQUE (base_currency_id, target_currency_id)
);


INSERT OR IGNORE INTO Currencies(code, full_name, sign)
VALUES ('USD', 'US Dollar', '$'),
('EUR', 'Euro', '€'),
('LEK', 'ALBANIA', 'L'),
('RUB', 'Russian Ruble', '₽');

INSERT OR IGNORE INTO ExchangeRates(base_currency_id, target_currency_id, rate)
VALUES
    ((SELECT id FROM Currencies WHERE code = 'USD'), (SELECT id FROM Currencies WHERE code = 'RUB'), 82.00),
    ((SELECT id FROM Currencies WHERE code = 'USD'), (SELECT id FROM Currencies WHERE code = 'LEK'), 83.80),
    ((SELECT id FROM Currencies WHERE code = 'EUR'), (SELECT id FROM Currencies WHERE code = 'USD'), 1.08);
