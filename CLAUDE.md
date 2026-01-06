# Hotzone Project Overview

A full-stack application that generates contextual conversation starters to naturally discuss the book "The Hot Zone" by Richard Preston, powered by Claude AI.

## Project Structure
- `src/`: Vue 3 frontend application (Vite, Tailwind CSS)
- `server/`: Go backend proxy server (Anthropic API integration)
- `public/`: Static assets for the frontend
- `dist/`: Production build output

## Tech Stack
- **Frontend:** Vue 3 (Composition API), Vite, Tailwind CSS
- **Backend:** Go 1.21, `net/http`, LRU Cache for rate limiting
- **AI:** Anthropic Claude API (specifically `claude-sonnet-4-20250514`)

## Development Commands

### Frontend
- `npm install`: Install dependencies
- `npm run dev`: Start Vite development server (usually http://localhost:5173)
- `npm run build`: Build for production
- `npm run preview`: Preview production build

### Backend
- `cd server && go mod download`: Install Go dependencies
- `cd server && go run main.go`: Start backend server (http://localhost:8080)

## Environment Setup
The backend requires a `.env` file in the `server/` directory:
```
CLAUDE_API_KEY=your_api_key_here
PORT=8080 (optional)
```

## Backend API Endpoints
- `POST /api/claude`: Proxy endpoint for Anthropic API. Includes IP-based rate limiting (25 requests/hour).
- `GET /health`: Basic health check.

## Code Conventions
- **Frontend:**
  - Use Vue 3 `<script setup>` syntax.
  - Tailwind CSS for styling with custom theme colors (`hotzone-red`, `hotzone-gold`, etc.).
  - Reactive state using `reactive` and `ref`.
- **Backend:**
  - Standard Go formatting (`go fmt`).
  - Error handling with clear HTTP status codes.
  - Logging of client IPs and rate limit status.

## Design System
Inspired by "The Hot Zone" book cover:
- **Background:** `bg-hotzone-dark` (#0A0A0A)
- **Primary:** `text-hotzone-red` (#FF4444)
- **Secondary:** `text-hotzone-gold` (#D4AF37)
- **Accent:** `text-hotzone-teal` (#4ECDC4)
- **Extra:** `text-hotzone-orange` (#FF6B35)
