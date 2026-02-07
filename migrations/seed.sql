CREATE TABLE users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	email TEXT UNIQUE,
	password_hash TEXT
);

CREATE TABLE assets (
	id INTEGER PRIMARY KEY,
	name TEXT
);

CREATE TABLE wallets (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER,
	asset_id INTEGER
);

CREATE TABLE ledger_entries (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	wallet_id INTEGER,
	amount INTEGER,
	type TEXT,
	reference_id TEXT UNIQUE,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO assets VALUES (1,'Gold Coins');
INSERT INTO users(email,password_hash) VALUES ('test@test.com','dummy');
INSERT INTO wallets(user_id,asset_id) VALUES (1,1);
