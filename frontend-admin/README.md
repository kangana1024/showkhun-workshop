# ShowKhun Admin Console

Web admin console for the ShowKhun IoT platform, built with Vite + React +
TypeScript and Tailwind CSS. It consumes the Go backend REST API and WebSocket
hub described in the repository root `README.md`.

## Stack

| Concern        | Choice                         |
| -------------- | ------------------------------ |
| Build tool     | Vite                           |
| UI             | React 19 + TypeScript          |
| Styling        | Tailwind CSS v4                |
| Routing        | React Router v7                |
| Server state   | TanStack Query v5              |
| Client state   | Zustand                        |
| Forms (step16) | React Hook Form + Zod          |
| Icons          | lucide-react                   |

## Getting started

```bash
npm install
npm run dev      # http://localhost:5174 (proxies /api -> http://localhost:3000)
```

Run the Go backend (`make run` in the repo root) so the console has an API to
talk to.

### Scripts

| Command             | Purpose                          |
| ------------------- | -------------------------------- |
| `npm run dev`       | start the dev server with HMR    |
| `npm run build`     | type-check and produce a build   |
| `npm run preview`   | serve the production build        |
| `npm run typecheck` | TypeScript project type-check    |
| `npm run lint`      | ESLint                           |

## Configuration

Configuration is read at build time from `VITE_*` environment variables (see
`.env.example`). In development the API base URL is left empty so requests go to
the same origin under `/api/v1` and the Vite dev server proxies them to the Go
backend (avoiding CORS). Set `VITE_API_BASE_URL` for a build that targets a
remote backend directly.

## Authentication

The backend has no authentication until workshop step-18. Until then the console
runs a local demo session: pick a role on the login screen to explore the UI.
The access token is held in memory only (never `localStorage`), and the API
client is already wired for bearer auth and a 401 refresh hook, so step-18 swaps
in real login/refresh without touching the rest of the app.
