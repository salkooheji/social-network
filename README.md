# Social Network

A full-stack social network built from scratch — Facebook-style features with a Go backend, a React frontend, real-time WebSocket chat, and SQLite with versioned migrations.

## Screenshots

![Feed](docs/screenshots/feed.png)

| Group chat | Private chat |
|---|---|
| ![Group chat](docs/screenshots/group-chat.png) | ![Chat](docs/screenshots/chat.png) |

| Profile | Login |
|---|---|
| ![Profile](docs/screenshots/profile.png) | ![Login](docs/screenshots/login.png) |

## Features

- **Authentication** — sessions & cookies, registration with avatar upload
- **Profiles** — public/private profiles, followers & following, close friends
- **Posts** — text + image posts with three privacy levels (public, followers, close friends), comments with images
- **Groups** — create/browse groups, invitations and join requests, group posts, group events with going/not-going RSVPs
- **Real-time chat** — private messages and group chat over WebSockets, emoji support
- **Notifications** — follow requests, group invites, join requests, event notifications — delivered live

## Tech Stack

| Layer     | Technology |
|-----------|------------|
| Frontend  | React 19, React Router 7, Axios, WebSocket API |
| Backend   | Go (net/http), gorilla/websocket |
| Database  | SQLite + golang-migrate (versioned migrations) |
| Infra     | Docker & Docker Compose |

## Architecture

```
frontend/            React SPA
  src/
    api/             Axios client & endpoint wrappers
    components/      Reusable UI (posts, chat, notifications, users)
    context/         Auth / Chat / Notification providers
    pages/           Route-level views
backend/             Go REST + WebSocket server
  pkg/
    controllers/     HTTP handlers (auth, posts, groups, chat, ...)
    middleware/      Sessions & auth guards
    db/migrations/   Versioned SQLite schema
    websocket/       Hub + client connection handling
```

## Running It

### With Docker (recommended)

```bash
docker compose up --build
```

- Frontend: http://localhost:3000
- Backend API: http://localhost:8080

### Manually

```bash
# Backend
cd backend
go run main.go

# Frontend (new terminal)
cd frontend
npm install
npm start
```

## What I Learned

- Designing a relational schema for a social graph (followers, groups, privacy levels) and evolving it safely with migrations
- Building a WebSocket hub in Go for concurrent real-time messaging
- Managing cross-cutting frontend state (auth, live notifications, chat) with React context
- Structuring a design system with CSS custom properties for a consistent dark UI
