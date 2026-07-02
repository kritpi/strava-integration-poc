# Strava Integration POC

A proof-of-concept Go application that integrates with the [Strava API v3](https://developers.strava.com/docs/reference/). It demonstrates three use-cases:

1. **Authenticate a user** via Strava OAuth2 and read their profile data.
2. **Sync running activities** — page through the athlete's activities and keep only the runs.
3. **Get an activity by ID** — fetch a single activity in full detail.

> [!IMPORTANT]
> **Strava now restricts API access to subscribers.** As of Strava's updated API
> Agreement, an authenticated athlete must hold an **active Strava subscription**
> for many `/activities` and athlete endpoints to return full data — non-subscriber
> tokens receive limited or empty responses. Make sure the Strava account you
> authorize with is a paying subscriber, otherwise the sync/detail steps in this
> POC will return little or nothing even though authentication itself succeeds.

---

## Prerequisites

- **Go 1.26+**
- A **Strava API application** — create one at <https://www.strava.com/settings/api>.
  From it you get:
  - **Client ID** — the app's "project id".
  - **Client Secret**.
  - **Authorization Callback Domain** — set this to `localhost` for local development.
- A Strava account with an **active subscription** (see the note above) to see real activity data.

---

## Setup

1. Copy the example environment file and fill in your credentials:

   ```bash
   cp .env.example .env
   ```

   ```dotenv
   # .env
   STRAVA_CLIENT_ID=your_client_id
   STRAVA_CLIENT_SECRET=your_client_secret
   STRAVA_REDIRECT_URI=http://localhost:8080/callback
   ```

   `STRAVA_REDIRECT_URI` must be consistent with your app's **Authorization
   Callback Domain** (`localhost` for the default above). `.env` is git-ignored.

2. Fetch dependencies (none beyond the standard library today) and build:

   ```bash
   go build ./...
   ```

---

## Running

```bash
go run .
```

What happens:

1. The program prints a Strava **authorization URL** and starts a local callback
   server on the redirect URI's port.
2. Open the URL in a browser and approve the requested scopes
   (`read`, `activity:read_all`).
3. Strava redirects back to `http://localhost:8080/callback?code=...`; the local
   server captures the `code` and exchanges it for an access token.
4. The program then prints the authenticated athlete, the list of running
   activities, and the detail of the first run.

Example output:

```
✅ Authenticated as Jane Doe (id=12345), token expires 2026-07-02T18:04:11+07:00

🏃 Found 3 running activities:
  - [987654321] Morning Run                     8.12 km  2026-06-30

📊 Activity 987654321 detail:
  name:      Morning Run
  sport:     Run
  distance:  8.12 km
  moving:    42m10s
  ...
```

---

## Architecture

The project follows a hexagonal (ports & adapters) layout:

```
main.go                              Entry point: OAuth callback flow + wiring
internal/
├── core/
│   ├── domain/strava.go             Domain models (Athlete, Activity, ...)
│   ├── service.go                   Service + StravaPort interface (the port)
│   ├── strava_authenticate.go       Use-case: authenticate + fetch athlete
│   ├── strava_sync_activities.go    Use-case: sync running activities
│   └── strava_get_activity_by_id.go Use-case: get one activity in detail
└── adapter/
    └── strava/                      Outbound adapter (Strava HTTP client)
        ├── client.go                Shared HTTP client, config, request helper
        ├── authenticate.go          AuthorizationURL / token exchange / athlete
        ├── sync_activities.go       List activities (paginated)
        └── get_activity_by_id.go    Get activity by id
```

- **domain** holds plain data models with no I/O.
- **core** orchestrates use-cases and depends only on the `StravaPort` interface,
  so the adapter is swappable and mockable in tests.
- **adapter/strava** is the only place that knows about Strava's HTTP API.

---

## Strava API notes

### Authentication (OAuth2)

Strava uses the OAuth2 **authorization-code** flow, not a static API key:

1. Redirect the user to `https://www.strava.com/oauth/authorize` with the
   client id, redirect URI, and requested scopes.
2. The user approves; Strava redirects back with a one-time `code`.
3. `POST https://www.strava.com/oauth/token` exchanges the `code` for an
   `access_token` (and `refresh_token`). The response also embeds the
   authenticated **athlete**, which is how "user data" is retrieved.

Access tokens expire (~6 hours). This POC does not implement refresh — it
re-authenticates each run.

### Pagination

The activity list endpoint (`GET /athlete/activities`) paginates with
`page` (1-based) and `per_page` (max **200**). This is the limit/offset
equivalent: `offset = (page - 1) * per_page`.

`GetUsersRunningActivities` walks pages automatically until a short/empty page
is returned (capped at `maxSyncPages` for safety) and filters to running
`sport_type` values (`Run`, `TrailRun`, `VirtualRun` — Strava collapses road,
treadmill/indoor, and track runs into `Run`).

### Rate limits

Strava enforces rate limits (by default 100 requests / 15 min and 1000 / day).
This POC does not implement backoff; keep `per_page` reasonable when syncing.

---

## Scope

This is a **proof of concept**, not production code. Out of scope: token
persistence/refresh, retry & rate-limit handling, webhooks, and automated tests.
