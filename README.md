# Guest Request Board

A small hotel tool built with Go and React. Guests or reception submit
requests (e.g. "extra towels"), and staff see them in one list, filter by
category, and mark them done.

![CI](https://github.com/ud4uddav/guest-request-board/actions/workflows/ci.yml/badge.svg)


## Features
- Go REST API: create requests, list them newest-first, mark done
- Automatic categorization (housekeeping, maintenance, front desk, other)
- React frontend with a form, category filter, and Done button
- Unit tests for the categorization logic

## Run locally
API:
    cd api
    go test ./...
    go run .

Frontend (in a second terminal):
    cd web
    npm install
    npm run dev

## What I'd add next
- Database (PostgreSQL) instead of in-memory storage
- Staff login
- LLM-based categorization and priority detection

