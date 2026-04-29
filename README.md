# Airplane Ticketing System in Go

A production-minded console Airplane Ticketing System built in Go. It supports authentication, admin flight management, flight search, booking, cancellation, modification, dynamic pricing, mock payments, JSON-lines persistence, logging, and unit tests.

## Features

- Register and login users with salted SHA-256 password hashes
- Default admin account created automatically on first run
- Admin tools to add, remove, list, and report flights
- Customer tools to search, book, cancel, modify, and view booking history
- Seat availability and sold-out protection
- Dynamic pricing with cabin class, demand, service fees, and tax
- Mock payment engine with generated receipt IDs
- JSON-lines persistence for users, flights, and bookings
- Lazy data loading inside services
- Timestamped logging to `airplane-ticketing.log`
- Unit tests for auth, booking, flight search, and pricing

## Project Structure

```text
AirplaneTicketingSystemGo/
  go.mod
  README.md
  cmd/ats/main.go
  data/
    bookings.jsonl
    flights.jsonl
    users.jsonl
  docs/
    ARCHITECTURE.md
  internal/
    auth/
    booking/
    flight/
    logx/
    model/
    payment/
    pricing/
    store/
    ui/
```

## Requirements

- Go 1.22 or later

This machine has portable Go installed at:

```powershell
D:\Tools\go\bin\go.exe
```

## Build

```powershell
cd "D:\AirplaneTicketingSystemGo"
D:\Tools\go\bin\go.exe build -o bin\ats.exe .\cmd\ats
```

## Run

```powershell
cd "D:\AirplaneTicketingSystemGo"
.\bin\ats.exe
```

Default admin login:

```text
username: admin
password: admin123
```

Sample flights are included in `data/flights.jsonl`.

## Test

```powershell
cd "D:\AirplaneTicketingSystemGo"
D:\Tools\go\bin\go.exe test ./...
```

## Usage

Admin:

```text
1. Login
Username: admin
Password: admin123
Admin -> Add flight / List flights / Remove flight / Reports
```

Customer:

```text
2. Register
Username: alice
Password: secret1
User -> Search flights -> Book ticket -> History
```

Use `*` for origin, destination, or date search wildcards.

