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

The console authenticates against the backend's JWT auth API (email + password
on the login screen). Token handling is deliberately XSS-conservative:

- The **access token** lives in the in-memory auth store and is attached as an
  `Authorization: Bearer` header on every API call.
- The **refresh token** is held in memory only — never `localStorage`,
  `sessionStorage` or a JS-readable cookie — so a full page reload simply
  requires signing in again rather than leaving a long-lived credential where an
  XSS payload could lift it.

On a 401 the API client makes one silent `/auth/refresh` attempt and retries the
request; if that fails the session is cleared and the router redirects to
`/login`. Routes are role-gated in the UI (`ProtectedRoute minRole=...`) for a
clean experience, but every decision is also enforced server-side — the client's
role is only ever taken from the signed token, never trusted for real access
control. The admin-only **Users** page (create/edit/disable accounts, assign
roles) is gated both in the UI and by the backend's admin RBAC.
