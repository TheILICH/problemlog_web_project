# Problem Log

Problem Log is a fullstack web app for tracking competitive programming practice (Codeforces style). You can register your own account, log problems with ratings and notes, organize them with tags, record attempts (`AC`, `WA`, `TLE`, `MLE`, `RE`, `CE`), check your progress stats, and see which old or failed problems need review.

Stack: **Go** (`chi` + `pgx`), **PostgreSQL 17**, **JWT + bcrypt**, **plain HTML/CSS/ES modules** served by **nginx**, all running in **Docker Compose**.

## What is inside

### Database models & relations
Schema lives in `migrations/00001_init.sql` through `migrations/00003_endterm.sql` (see `docs/er-diagram.mmd`):
- **users <-> profiles (1-1)**: `profiles.user_id` is both primary key and foreign key, so every user gets one profile.
- **users -> problems (1-N)**: each problem belongs to a `user_id`, and every problem query filters by the logged-in user.
- **problems -> attempts (1-N)**: logging an `AC` automatically sets the problem to `solved`, and deleting attempts recalculates the status.
- **problems <-> tags (N-N)**: joined via `problem_tags` so topic tags are shared across the app.
- **revoked_tokens**: stores SHA-256 hashes of logged-out JWTs until they expire, so logging out actually invalidates the token on the server too.

Only the 12 default topic tags are seeded on startup (`migrations/00002_seed_tags.sql`). There are no demo accounts or hardcoded credentials — every user registers through `#/signup`.

### Guest vs Authenticated users
- **Guest**: can open the Home overview (`#/home`, backed by `GET /overview`), browse the public tag catalog (`#/tags`) with live search, sorting, and pagination, and sign up or log in.
- **Authenticated user**: unlocks personal problem tracking (`#/problems`) with search, status/tag/rating filters, sorting, and pagination; full problem detail (`#/problems/:id`) with attempt logging and tag attach/detach; personal progress stats (`#/stats`); the review queue (`#/review`); creating/editing/deleting tags (`#/tags`); and full account management (`#/profile`).

### Frontend structure
All API requests are kept out of the page components:
- `frontend/public/js/api.js` - `fetch` wrapper, JWT token storage, `401` session-expired handling, query string helper
- `frontend/public/js/services.js` - separated service layer (`overviewService`, `authService`, `profileService`, `problemsService`, `tagsService`, `insightsService`)
- `frontend/public/js/app.js` - hash router that parses both path and query params (`#/problems?q=dp&status=solved&page=2`), so refreshing the page keeps the exact view and filters
- `frontend/public/js/pages/*.js` - UI rendering only

## API documentation & Postman

- Full endpoint reference (all routes, query params, bodies, status codes): `docs/API.md`
- Postman Collection: `postman/problem-log.postman_collection.json` (creates a fresh user via signup, tests public routes, auth, logout revocation, CRUD, search/filter/sort/pagination, stats, review, error cases, and deletes the test account at the end).

## How to run

1. Copy `.env.example` to `.env` and fill in your own `POSTGRES_PASSWORD` and `JWT_SECRET` (at least 32 characters).
2. Start all three containers (`db`, `backend`, `frontend`):

```bash
docker compose up --build
```

3. Open the app:
- Web app: `http://localhost:3000`
- REST API: `http://localhost:8080`

To wipe the database and run migrations fresh:

```bash
docker compose down -v
docker compose up --build
```
