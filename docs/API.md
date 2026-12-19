# Problem Log API Documentation

Base URL when running with Docker Compose:
- Direct API: `http://localhost:8080`
- Through frontend nginx proxy: `http://localhost:3000/api`

Every error response uses the same JSON format:

```json
{ "error": "short explanation of what went wrong" }
```

Common status codes:
- `200 OK` - request worked
- `201 Created` - new row created
- `204 No Content` - deleted, logged out, or password updated
- `400 Bad Request` - validation failed or bad query param
- `401 Unauthorized` - missing, expired, invalid, or logged-out JWT token
- `404 Not Found` - item does not exist or belongs to another user
- `409 Conflict` - duplicate username, problem `(platform, external_id)`, or tag name

Protected endpoints require header:

```text
Authorization: Bearer <jwt_token>
```

---

## Public Endpoints

### `GET /`
Returns service name and a list of public and protected routes.

### `GET /health`
Pings PostgreSQL. Returns `200` with `{"status":"ok","db":"up"}` or `503` if DB is down.

### `GET /overview`
Returns anonymized community stats for the public home page (no user info):

```json
{
  "total_tags": 12,
  "total_problems": 4,
  "total_attempts": 6,
  "top_tags": [
    { "id": 5, "name": "dp", "description": "Dynamic programming", "problem_count": 2, "created_at": "..." }
  ]
}
```

### `GET /tags`
Public paginated list of shared topic tags.

Query parameters:
- `q` - case-insensitive search in `name` and `description`
- `sort` - `name` (default), `problem_count`, `created_at`
- `order` - `asc` or `desc`
- `page` - integer >= 1 (default `1`)
- `limit` - integer `1..200` (default `12`)

Response `200`:

```json
{
  "items": [
    { "id": 1, "name": "dp", "description": "Dynamic programming", "problem_count": 3, "created_at": "..." }
  ],
  "page": 1,
  "limit": 12,
  "total": 12,
  "total_pages": 1
}
```

### `GET /tags/{id}`
Returns one tag by id (`200` or `404`).

---

## Authentication

### `POST /auth/signup`
Creates a new account + empty profile and returns a 24h JWT.

Body:
```json
{ "username": "coder_01", "password": "strongpassword" }
```
- `username`: 3-30 characters (`a-z`, `0-9`, `_`), saved lowercase
- `password`: 8-72 characters, stored as bcrypt hash

Response `201`:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "expires_at": "2026-12-20T10:00:00Z",
  "user": {
    "id": 1,
    "username": "coder_01",
    "created_at": "...",
    "profile": { "codeforces_handle": "", "target_rating": null, "bio": "", "updated_at": "..." }
  }
}
```

### `POST /auth/login`
Same body as signup. Returns `200` with `token`, `expires_at`, and `user`, or `401` on wrong username or password.

### `POST /auth/logout` (Protected)
Saves a SHA-256 hash of the current JWT into `revoked_tokens` until its expiration time and returns `204`. Any later request using that token gets `401`.

---

## Profile & Account (Protected)

| Method | Path | Body | Response |
|---|---|---|---|
| `GET` | `/me` | - | `200` current user + profile |
| `PATCH` | `/me` | `{"username":"new_name"}` | `200` updated user (`409` if taken) |
| `PUT` | `/me/password` | `{"current_password":"...","new_password":"..."}` | `204` (`400` if current wrong) |
| `PUT` | `/me/profile` | `{"codeforces_handle":"...","target_rating":1600,"bio":"..."}` | `200` updated user |
| `DELETE` | `/me` | - | `204` deletes account + all user data |

---

## Problems (Protected, scoped to current user)

### `GET /problems`
Paginated list of the logged-in user's problems.

Query parameters:
- `q` - search in `title`, `external_id`, `notes`
- `tag` - exact tag name (lowercase)
- `status` - `todo`, `attempted`, or `solved`
- `min_rating`, `max_rating` - integers (`min_rating <= max_rating`)
- `sort` - `created_at` (default), `updated_at`, `rating`, `title`, `external_id`, `status`, `id`
- `order` - `desc` (default) or `asc`
- `page` - integer >= 1 (default `1`)
- `limit` - integer `1..200` (default `10`)

Response `200`:
```json
{
  "items": [
    {
      "id": 1,
      "platform": "codeforces",
      "external_id": "4A",
      "title": "Watermelon",
      "rating": 800,
      "tags": ["brute force", "math"],
      "status": "todo",
      "notes": "even and > 2",
      "created_at": "...",
      "updated_at": "..."
    }
  ],
  "page": 1,
  "limit": 10,
  "total": 1,
  "total_pages": 1
}
```

### `POST /problems`
Creates a problem (`status` starts as `todo`). Missing tags are auto-created and linked. Returns `201`.

### `GET /problems/{id}`
Returns one problem owned by the current user (`200` or `404`).

### `PUT /problems/{id}`
Full replacement of a problem (`platform`, `external_id`, `title`, `rating`, `status`, `tags`, `notes`). Returns `200`.

### `PATCH /problems/{id}`
Partial update of one or more of `title`, `rating`, `tags`, `status`, `notes`. Returns `200`.

### `DELETE /problems/{id}`
Deletes the problem and cascades its attempts and tag links. Returns `204`.

---

## Attempts (Protected)

### `GET /problems/{id}/attempts`
Lists all attempts for a problem, newest first (`200`).

### `POST /problems/{id}/attempts`
Body: `{"verdict":"AC","minutes":25}` (optional `attempted_at`).
Verdicts: `AC`, `WA`, `TLE`, `MLE`, `RE`, `CE`.
Also updates the parent problem status (`AC` -> `solved`, non-AC from `todo` -> `attempted`). Returns `201`.

### `DELETE /problems/{id}/attempts/{attemptId}`
Deletes an attempt and recalculates the parent problem status. Returns `204`.

---

## Tags & Problem-Tag Links (Protected mutations)

| Method | Path | What it does |
|---|---|---|
| `POST` | `/tags` | Create a new shared tag (`201`, `409` if exists) |
| `PATCH` | `/tags/{id}` | Edit tag name or description (`200`) |
| `DELETE` | `/tags/{id}` | Delete a tag (`204`) |
| `GET` | `/tags/{id}/problems` | Paginated list of current user's problems with this tag (`200`) |
| `GET` | `/problems/{id}/tags` | Tags attached to this problem (`200`) |
| `PUT` | `/problems/{id}/tags/{tagId}` | Attach tag to problem (`200`) |
| `DELETE` | `/problems/{id}/tags/{tagId}` | Detach tag from problem (`204`) |

---

## Stats & Review (Protected)

### `GET /stats`
Returns total problems, solved count, breakdown by tag (`by_tag`), and breakdown by 200-point rating bucket (`by_rating`).

### `GET /review`
Returns problems where the latest attempt was not `AC` or was solved more than 14 days ago.
