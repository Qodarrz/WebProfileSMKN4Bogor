# Eco-Friendly Gamification Web Client

The frontend interface for the Eco-Friendly Gamification system. A modern, responsive web application handling user interaction, dashboard visualization, and store/mission management.

## Tech Stack
- **Framework:** Next.js 15 (App Router)
- **Styling:** TailwindCSS v4
- **UI Components:** Radix UI, Lucide React
- **Icons:** Tabler Icons, Lucide
- **Utilities:** `clsx`, `tailwind-merge`
- **Charts:** Recharts

## Features
- **Dashboard:** Visual overview of carbon footprint and points.
- **Mission Center:** View and track active eco-missions.
- **Store:** Redeem points for coupons and items.
- **Profile:** Manage user settings and view earned badges.
- **Responsive Design:** Optimized for various devices.

## Getting Started

1. **Install Dependencies**
   ```bash
   npm install
   # or
   yarn install
   # or
   pnpm install
   # or
   bun install
   ```

2. **Setup Environment Variables**
   If required, create a `.env.local` file with necessary backend API endpoints.

3. **Run Development Server**
   ```bash
   npm run dev
   ```

4. **Open in Browser**
   Navigate to [http://localhost:3000](http://localhost:3000) to view the application.

## Project Structure
- `app/`: Next.js App Router pages and layouts.
- `components/`: Reusable UI components (Buttons, Cards, etc.).
- `lib/`: Utility functions and libraries.
- `hooks/`: Custom React hooks.
- `public/`: Static assets.
