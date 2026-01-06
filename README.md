# How Hot is the Zone?

A Vue.js application that helps you naturally bring up "The Hot Zone" by Richard Preston in conversations with your friends.

## About

Ever wanted to talk to your friend about The Hot Zone and Ebola, but didn't know how to bring it up naturally? This app uses Claude AI to generate creative, contextual conversation starters based on your friend's personality, interests, and the setting of your conversation.

## Setup

### 1. Install Frontend Dependencies

```bash
npm install
```

### 2. Install Go Dependencies

```bash
cd server
go mod download
cd ..
```

### 3. Configure Your Claude API Key

1. Copy the `.env.example` file to `.env` in the server folder:
   ```bash
   cp server/.env.example server/.env
   ```

2. Open `server/.env` and add your Claude API key:
   ```
   CLAUDE_API_KEY=your_actual_api_key_here
   ```

   You can get an API key from [Anthropic's Console](https://console.anthropic.com/)

### 4. Run the Backend Server

In one terminal, start the Go backend server:

```bash
cd server
go run main.go
```

The server will run on `http://localhost:8080`

### 5. Run the Frontend Development Server

In another terminal, start the Vue frontend:

```bash
npm run dev
```

The app will be available at `http://localhost:5173` (or another port if 5173 is in use).

**Note:** Both servers need to be running for the app to work properly.

## Usage

1. Fill out the form with details about your friend:
   - **Friend's Name**: Personalizes the suggestions
   - **Interests/Hobbies**: Their interests that might connect to the book
   - **Conversation Setting**: Where you'll be talking (coffee, dinner, etc.)
   - **Relationship**: How well you know them

2. Click "Generate Suggestions"

3. Get 4 AI-powered conversation pivots ranked from most subtle to most direct, each with specific Ebola facts woven in naturally!

## Build for Production

```bash
npm run build
```

The built files will be in the `dist` directory.

## Technologies

- **Vue 3** - Frontend framework
- **Vite** - Build tool
- **Tailwind CSS** - Styling
- **Go** - Backend API proxy server
- **Claude AI (Sonnet)** - AI-powered suggestions
- **Anthropic API** - Claude API integration

## Theme

The design is inspired by the cover of "The Hot Zone" by Richard Preston, featuring:
- Dark, dramatic background
- Red/orange primary colors
- Gold/yellow accents
- Teal highlights

## Architecture

The application uses a Go backend server as a proxy to the Claude API. This keeps your API key secure on the server side and avoids CORS issues with direct browser-to-API calls. The Vue frontend communicates with the Go server, which then forwards requests to the Claude API.
