# ProblemLog — Full-Stack Web App & Go REST API

**ProblemLog** is a full-stack web application and REST API built with **Go (`chi` + `pgx`)**, **PostgreSQL 17**, **Vanilla JS (SPA)**, and **nginx** in **Docker Compose**. It lets competitive programmers track problems, log attempt verdicts (`AC`, `WA`, `TLE`, `MLE`, `RE`, `CE`), organize topic tags, view progress stats, and maintain a spaced-repetition review queue.

> **Mobile Companion:** This exact Go REST API also powers the **[ProblemLog Android App](https://github.com/TheILICH/problemlog_mobile_project#readme)** (Kotlin + Jetpack Compose + Room + WorkManager).

---

## System Architecture

```mermaid
flowchart LR
    BROWSER["Browser SPA\n(Vanilla JS + Hash Router\n+ Service Layer)"]
    NGINX["nginx Container\nPort 3000\n/api/* reverse proxy"]
    GO["Go API Container\nchi + pgx + JWT + bcrypt\nPort 8080"]
    PG[("PostgreSQL 17\nbackend-net only\n(not exposed to browser)")]

    BROWSER <--> NGINX
    NGINX <-->|"/api/* -> :8080/*"| GO
    GO <--> PG
```

---

## PostgreSQL Database Schema (ER Diagram)

```mermaid
erDiagram
    USERS ||--|| PROFILES : "has (1-1)"
    USERS ||--o{ PROBLEMS : "owns (1-N)"
    PROBLEMS ||--o{ ATTEMPTS : "has (1-N)"
    PROBLEMS ||--o{ PROBLEM_TAGS : ""
    TAGS ||--o{ PROBLEM_TAGS : ""

    USERS {
        bigint id PK
        text username "UNIQUE, lowercase"
        text password_hash "bcrypt"
        timestamptz created_at
    }
    PROFILES {
        bigint user_id PK,FK
        text codeforces_handle
        int target_rating "800-3500, nullable"
        text bio
        timestamptz updated_at
    }
    PROBLEMS {
        bigint id PK
        bigint user_id FK
        text platform
        text external_id "UNIQUE with user_id + platform"
        text title
        int rating "800-3500, nullable"
        text status "todo / attempted / solved"
        text notes
        timestamptz created_at
        timestamptz updated_at
    }
    ATTEMPTS {
        bigint id PK
        bigint problem_id FK
        text verdict "AC WA TLE MLE RE CE"
        int minutes
        timestamptz attempted_at
    }
    TAGS {
        bigint id PK
        text name "UNIQUE, lowercase"
        text description
        timestamptz created_at
    }
    PROBLEM_TAGS {
        bigint problem_id PK,FK
        bigint tag_id PK,FK
    }
    REVOKED_TOKENS {
        text token_hash PK "SHA-256 of JWT"
        timestamptz expires_at
    }
```

---

## Guest vs Authenticated User

| Feature | Guest | Authenticated User |
| --- | --- | --- |
| Home overview (live DB counts & popular tags) | Yes | Yes |
| Public Tag catalog (search, sort, paginate) | Read-only | Full CRUD (add/edit/delete) |
| Personal Problem Log CRUD + search/filter/sort/pagination | Blocked (`401` / redirected to `#/login`) | Yes |
| Attempt history & automatic status transitions (SQL transactions) | Blocked | Yes |
| Personal Stats & Spaced-Repetition Review Queue | Blocked | Yes |
| Profile management (handle, target rating, bio, username, password) | Blocked | Yes |

> **No Demo Accounts:** Users register their own accounts via `#/signup`. Passwords are salted and hashed with `bcrypt`, JWTs include a random `jti` (`crypto/rand`), and `POST /auth/logout` revokes tokens server-side in `revoked_tokens`.

---

## Key REST API Endpoints

| Access | Method & Path | Description |
| --- | --- | --- |
| Public | `GET /health`, `GET /overview` | Health check + live public DB summary |
| Public | `POST /auth/signup`, `POST /auth/login` | Register / sign in (returns JWT + user) |
| Public | `GET /tags?q=&sort=&order=&page=&limit=` | Paginated tag catalog |
| Auth | `POST /auth/logout` | Server-side JWT revocation (`204`) |
| Auth | `GET /me`, `PATCH /me`, `PUT /me/profile`, `PUT /me/password` | Account & profile management |
| Auth | `GET /problems?q=&status=&tag=&min_rating=&max_rating=&sort=&order=&page=&limit=` | Filtered, sorted, paginated problems |
| Auth | `POST /problems`, `GET /problems/{id}`, `PUT /problems/{id}`, `DELETE /problems/{id}` | Problem CRUD (owner-scoped) |
| Auth | `POST /problems/{id}/attempts`, `DELETE /problems/{id}/attempts/{attemptId}` | Transactional attempt logging & status recalculation |
| Auth | `GET /stats`, `GET /review` | Aggregated progress stats & review queue |

---

## How to Run (Setup Guide)

### Step 1: Configure & Start with Docker Compose

Requires **Docker Desktop**.

```bash
cp .env.example .env
# Edit .env and set POSTGRES_PASSWORD and a 32+ character JWT_SECRET
docker compose up --build
```

* **Web App:** `http://localhost:3000`
* **Go API Health:** `http://localhost:8080/health`

### Step 2: Run Automated Tests

* **Go unit tests:** `go test ./...`
* **Postman Collection:** Import `postman/ProblemLog_Endterm.postman_collection.json` into Postman and click **Run collection** -> **52/52 assertions pass** (covers guest access, signup, logout revocation `401`, CRUD, filters, sorting, pagination, transactions, and cleanup).

---

## Screenshots

| Guest Home (Live DB Counts) | Problems (Filter, Sort & Pagination) | Problem Detail & Attempts |
| --- | --- | --- |
| ![Guest Home](screenshots/web_guest_home.png) | ![Problems](screenshots/web_problems.png) | ![Detail](screenshots/web_detail.png) |

| Progress Stats | Remote Profile | Postman Suite (52/52 Pass) |
| --- | --- | --- |
| ![Stats](screenshots/web_stats.png) | ![Profile](screenshots/web_profile.png) | ![Postman](screenshots/web_postman.png) |