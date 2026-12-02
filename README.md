# Gardener

Gardener is a small gardening community application: registered users publish
public or private garden diaries, add text/image posts, collaborate in topic
forums, and submit diaries to community challenges. PostgreSQL keeps user,
diary, forum, challenge, and post data; the Go API provides authentication and
authorization; a React client and WebSocket notifications provide the user
experience.

## Run locally

Requirements: Docker Engine with Compose v2, `openssl`, and `make` (optional).

```sh
cp .env.example .env
```

Edit `.env`: set a local database password, generate a signing key with
`openssl rand -hex 32`, and set a separate Grafana password. The example values
are deliberately rejected placeholders; never use them as credentials.

```sh
docker compose up --build -d
docker compose ps
```

Open [http://localhost:5050](http://localhost:5050). API and database ports are
available on `8080` and `5432` by default. The PostgreSQL image initializes
`init.sql` only when its named volume is first created. `docker compose down`
keeps data; `docker compose down -v` deletes the local database and is
destructive.

For frontend development with Vite, run the database and backend with Compose,
then use `cd frontend && npm ci && npm run dev`.

## User journeys

1. **Register and start a diary:** register with a name, email and password;
   log in; create a public or private garden diary and add the first text/image
   post. Authentication, password hashing, access checks and persistent
   PostgreSQL writes are involved.
2. **Collaborate:** open a forum, add a post, and follow live updates; mark a
   forum solution when the question is resolved. Posts and forum ownership are
   stored independently from the browser session.
3. **Join a challenge:** browse community challenges, submit an eligible
   public diary, and review its score/submission state.
4. **Recover from an error:** a wrong password returns an unauthorized response;
   retry with the correct password. If PostgreSQL is unavailable, the API's
   `/readyz` probe fails and Compose/Kubernetes withholds traffic; restore from
   a database backup using the procedure in
   [operations](docs/operations.md#backup-and-tested-restore).

The registration → failed login → successful login → diary plus post flow is
exercised by an automated API integration test against PostgreSQL.

## Verification

```sh
(cd backend && go test -race ./... && go vet ./...)
(cd frontend && npm ci && npm run lint && npm run build && npm audit --audit-level=high)
```

The API integration test is skipped unless `TEST_DATABASE_URL` points to a
database initialized from `init.sql`. CI starts PostgreSQL, loads the fixture,
and runs that full user journey. The GitHub Actions supply-chain job scans
secrets, source and built images, and publishes CycloneDX SBOM artifacts.

## Operations and design

- [Architecture and decisions](docs/projekt_dokumentacio.md)
- [Operations, CI/CD, GitOps, metrics and recovery](docs/operations.md)
- [AI-supported work and human verification](prompts/hasznalat.md)

Local monitoring is available with `docker compose --profile observability up
--build -d`; Prometheus listens on `9090` and Grafana on `3000`. Deployable
Kustomize overlays are in `deploy/overlays/{staging,production}`. Staging is
reconciled by Argo CD; production is a separate reviewed promotion.
