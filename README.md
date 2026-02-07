# Wallet Service – Backend Engineer Assignment

This project implements a **ledger-based internal wallet service** for a high-traffic application such as a gaming or loyalty rewards platform.

The system ensures **strong data integrity**, **transactional correctness**, and **concurrency safety**, even under heavy load.

---

## 🚀 Features

- User authentication using **JWT**
- Secure password storage using **bcrypt**
- Closed-loop wallet system (non-transferable virtual credits)
- Ledger-based accounting (audit-friendly)
- Concurrency-safe debit operations
- Idempotent transactions via reference IDs
- SQLite database (pure Go driver, no CGO)

---

## 🛠 Tech Stack

- **Language**: Go
- **Framework**: Gin
- **Database**: SQLite (`modernc.org/sqlite`)
- **Authentication**: JWT (`golang-jwt`)
- **Password Hashing**: bcrypt

---

## 📁 Project Structure
wallet-service/
├── cmd/server/main.go
├── internal/
│ ├── db/
│ ├── handler/
│ ├── middleware/
│ └── model/
├── migrations/seed.sql
├── go.mod
└── README.md

## 🧱 Database Design

### Tables
- `users` – stores user credentials
- `assets` – defines wallet asset types
- `wallets` – user wallets per asset
- `ledger_entries` – immutable transaction ledger

Wallet balance is **derived from the ledger**, not stored directly.

---

## 🔐 Authentication

- Users authenticate via email & password
- Passwords are hashed using bcrypt
- JWT is issued on login
- All wallet APIs require a valid JWT

---

## 📡 API Endpoints

### Auth
- `POST /auth/register`
- `POST /auth/login`

### User
- `GET /me`

### Wallet
- `GET /wallets/{asset_id}/balance`
- `POST /wallets/credit`
- `POST /wallets/debit`
- `GET /wallets/{asset_id}/transactions`

### Infra
- `GET /health`

---

## ⚙️ Setup & Run

### 1. Clone Repository
```bash
git clone https://github.com/PalashSinha14/wallet-service.git
cd wallet-service

2. Install Dependencies
go mod tidy

3. Run Database Seed
sqlite3 wallet.db < migrations/seed.sql

4. Run Application
go run ./cmd/server


Server runs on:

http://localhost:8080

🔒 Concurrency & Integrity Strategy

All credit/debit operations run inside database transactions

Debit flow checks balance before insertion

Ledger entries are append-only

Reference IDs enforce idempotency

SQLite transactional locking prevents race conditions

📌 Assumptions

Payments are assumed successful (external system)

Authentication is minimal but secure

Admin authorization is simplified

✅ Conclusion

This system prioritizes correctness, safety, and clarity over unnecessary complexity.
It is designed to be production-ready, auditable, and scalable with minimal changes.

Author: Palash Sinha
Role Applied: Backend Engineer