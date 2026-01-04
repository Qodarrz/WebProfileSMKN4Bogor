# Eco-Friendly Gamification API

A Golang-based REST API for a gamified eco-tracking application. This system manages user missions, carbon footprint tracking, electronics recycling coupons, and vehicle logs. Built with clean architecture principles.

## Tech Stack
- **Language:** Go 1.23+
- **Framework:** Echo v4
- **Database:** PostgreSQL 17
- **Authentication:** JWT (JSON Web Tokens)
- **Drivers:** `lib/pq`

## Features
- **User Management:** Authentication and profile handling.
- **Gamification:**
    - **Missions:** Users can complete eco-friendly missions.
    - **Badges:** Earn badges for achievements.
    - **Points:** Transaction system for earning and spending points.
- **Carbon Tracking:**
    - Log usage of vehicles and electronics.
    - Calculate carbon footprint (implied).
- **Store & Coupons:** Redeem points for coupons or items.

## Prerequisities
- Go 1.23 or higher
- PostgreSQL 17

## Getting Started

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd backend
   ```

2. **Setup Environment Variables**
   Copy the example environment file and configure your database credentials.
   ```bash
   cp .env.example .env
   ```
   *Update `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, and `DB_NAME` in `.env`.*

3. **Install Dependencies**
   ```bash
   go mod tidy
   ```

4. **Run the Server**
   ```bash
   go run main.go
   ```
   The server will start on port `1323` (default).

## Project Structure
- `config/`: Database connection setup.
- `controller/`: Request handlers (HTTP layer).
- `dto/`: Data Transfer Objects for validation.
- `middlewares/`: Custom middlewares (Auth, Logging).
- `model/`: Database schemas/structs.
- `repository/`: Database access layer.
- `routes/`: API route definitions.
- `service/`: Business logic layer.
