# Issue Pilot Frontend

React + TypeScript + Vite frontend for Issue Pilot. It supports GitHub Issue URL import, GitHub connection status, manual fallback, task polling, approval, and links to published comments.

## Development

```powershell
npm.cmd install
npm.cmd run dev
```

The Vite server runs at `http://localhost:5173` and proxies API calls to `http://localhost:8080`.

## Production

Run the complete stack from `Backend`:

```powershell
docker compose up --build
```

Open `http://localhost:3000`.
