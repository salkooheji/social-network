# Social Network

![Go](https://img.shields.io/badge/Go-1.23-00ADD8?logo=go&logoColor=white)
![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black)
![SQLite](https://img.shields.io/badge/SQLite-migrations-003B57?logo=sqlite&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)
![WebSockets](https://img.shields.io/badge/WebSockets-realtime-7C5CFF)

A full-stack social network built from scratch — Facebook-style features with a Go backend, a React frontend, real-time WebSocket chat, and SQLite with versioned migrations. No frameworks on the backend: routing, sessions, and middleware are hand-rolled on `net/http`.

## Screenshots

### Feed

![Feed](docs/screenshots/feed.png)

| Group chat | Private chat |
|---|---|
| ![Group chat](docs/screenshots/group-chat.png) | ![Chat](docs/screenshots/chat.png) |

| Profile | Login |
|---|---|
| ![Profile](docs/screenshots/profile.png) | ![Login](docs/screenshots/login.png) |

## Features

- **Authentication** — session-based auth with cookies, registration with avatar upload
- **Profiles** — public/private profiles, followers and following, close friends
- **Posts** — text and image posts with three privacy levels (public, followers, close friends), comments with images
- **Groups** — creation, invitations, join requests, group posts, and group events with going/not-going RSVPs
- **Real-time chat** — private and group messaging over WebSockets, with emoji support and online presence
- **Live notifications** — follow requests, group invites, join requests, and events, delivered over the socket the moment they happen

## Tech Stack

| Layer     | Technology |
|-----------|------------|
| Frontend  | React 19, React Router 7, Axios, native WebSocket API |
| Backend   | Go (`net/http`, no web framework), gorilla/websocket |
| Database  | SQLite with golang-migrate versioned migrations |
| Infra     | Docker & Docker Compose |

## Architecture

```
frontend/            React SPA
  src/
    api/             Axios client & endpoint wrappers
    components/      Reusable UI (posts, chat, notifications, users)
    context/         Auth / Chat / Notification providers
    hooks/           Shared WebSocket singleton
    pages/           Route-level views
backend/             Go REST + WebSocket server
  pkg/
    controllers/     HTTP handlers (auth, posts, groups, chat, ...)
    middleware/      Sessions & auth guards
    services/        Business logic & data access
    db/migrations/   Versioned SQLite schema
    websocket/       Hub + per-client connection handling
```

The backend keeps one WebSocket hub that maps user IDs to live connections; controllers push notifications and chat messages through it, and the frontend fans them out to React contexts via a single shared socket. The UI is built on a CSS design-token system — one `:root` palette drives every component, which is what keeps the dark theme consistent across 29 stylesheets.

## Running It

### With Docker (recommended)

```bash
docker compose up --build
```

- Frontend: http://localhost:3000
- Backend API: http://localhost:8080

The database is seeded automatically on first run with demo users and posts (any seeded account logs in with the password `password`).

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

## Engineering Notes

Things this project taught us the hard way:

- **Designing a social graph in SQL** — followers with pending/accepted states, three-tier post privacy, and group membership, evolved safely with versioned migrations
- **Concurrency in Go** — a WebSocket hub handling many clients with mutex-guarded connection maps and non-blocking sends
- **WebSocket lifecycle in React** — a shared socket must survive component unmounts and route changes; tearing it down per-component silently kills real-time delivery
- **Defensive frontend patterns** — an image `onError` fallback that pointed at a missing file once produced an infinite retry loop; the fix (fall back exactly once) is three lines and permanent
- **Design tokens at scale** — migrating 29 hand-styled stylesheets onto a single CSS variable palette, and scoping component tokens so modals can't leak styles app-wide

## Team

Originally built as a five-person group project for the 01Edu curriculum by:

- salkoohe
- abalshaikh
- kalateya
- aaloraif
- salhamad

This repository is the finished project with a fully redesigned UI and a round of deep bug fixes (WebSocket lifecycle, notification delivery, session data, and seed tooling).