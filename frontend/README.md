# Payment Dashboard — Frontend

Vue 3 + TypeScript + Vite SPA for the internal payment monitoring dashboard.

## Tech Stack

- Vue 3 (Composition API)
- TypeScript
- Vite
- Pinia (state management)
- Vue Router
- Tailwind CSS v4
- Vitest (unit testing)

## Setup

```bash
# Install dependencies
npm install

# Create env file
cp .env.example .env

# Start dev server
npm run dev
```

## Environment Variables

Create `frontend/.env`:

```env
VITE_API_URL=http://localhost:8080
```

## Scripts

| Command | Description |
|---------|-------------|
| `npm run dev` | Start dev server at http://localhost:5173 |
| `npm run build` | Build for production |
| `npm run preview` | Preview production build |
| `npm run test:unit` | Run unit tests |
| `npm run type-check` | TypeScript type check |
| `npm run format` | Format with Prettier |

## Project Structure

```
src/
├── components/
│   ├── Navbar.vue          # Top nav with user dropdown + logout
│   └── ui/                 # Reusable UI components (Card, etc.)
├── lib/
│   ├── format.ts           # formatRupiah, formatDate utilities
│   └── utils.ts            # Tailwind class utility
├── router/
│   └── index.ts            # Routes + auth guard
├── services/
│   ├── auth.ts             # Login API call
│   └── payments.ts         # Payments API call
├── stores/
│   └── auth.ts             # Pinia auth store (token, role, email)
└── views/
    ├── Login.vue           # Login page
    └── Dashboard.vue       # Protected payment dashboard
```
