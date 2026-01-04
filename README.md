# JHIC-System Platform

A comprehensive eco-tracking solution designed to gamify carbon footprint reduction. This monorepo contains both the backend API and the frontend web client.


## Tech Stack Overview

### Backend (`/backend`)
- **Language:** Go (Golang)
- **Framework:** Echo
- **Database:** PostgreSQL
- **Key Features:** User Management, Menu Management, Content Management, Store/Coupon System, REST API.

### Frontend (`/frontend`)
- **Framework:** Next.js (App Router)
- **Styling:** TailwindCSS
- **Key Features:** Dashboard Visualization, Menu Management, Content Management, Store/Coupon System, Responsive UI.

## Quick Start

### Prerequisites
- Go 1.23+
- Node.js & npm/yarn
- PostgreSQL 17

### Running Locally

1. **Start the Backend**
   ```bash
   cd backend
   cp .env.example .env
   # Update .env with DB credentials
   go mod tidy
   go run main.go
   ```

2. **Start the Frontend**
   ```bash
   cd frontend
   npm install
   npm run dev
   ```

3. **Access the App**
   - Web Client: [http://localhost:3000](http://localhost:3000)
   - API Endpoint: [http://localhost:1323](http://localhost:1323)

## Project Structure
- `/backend`: Go API source code.
- `/frontend`: Next.js web application.
