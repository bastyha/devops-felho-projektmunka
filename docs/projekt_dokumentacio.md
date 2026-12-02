# Architektúra és döntések

## Rendszerhatár és komponensek

```text
Browser
  └── React/Vite build served by unprivileged Nginx
       ├── /api/* → Go HTTP API
       └── /ws/*  → Go WebSocket hub
                         └── PostgreSQL 16
```

The user-facing system is a gardening community, not a generic CRUD sample:
authenticated users create private/public diaries and image/text posts,
collaborate in forums with live notifications, and participate in scored
community challenges. PostgreSQL stores the data and the API enforces user and
administrator access. The existing Go standard-library HTTP server keeps the
backend small enough for one maintainer; React is already a familiar,
independently buildable client.

The workload is stateful because PostgreSQL data must survive restarts. The
database volume is the source of truth; containers are replaceable. Images and
avatars are currently stored in PostgreSQL bytea fields, so database backup
includes the application content and no object-storage service is needed for
this scale.

## Technológiai és üzemeltetési döntések

| Döntés | Indoklás és alternatíva |
| --- | --- |
| PostgreSQL 16, Docker Compose locally | Existing schema and repository queries already target PostgreSQL. The pinned major version avoids accidental dump/runtime incompatibility. Managed PostgreSQL would be appropriate for a production service but is unnecessary for a one-person reproducible submission. |
| Go `net/http` + `sqlx` | Existing API and repositories are small and have no framework requirement. Adding a framework would not improve the system's scope. Prometheus instrumentation uses the standard client library. |
| React static build + unprivileged Nginx | Existing UI is a client-side app, so there is no need to run a Node server in production. Nginx serves the frontend and proxies API/WebSocket requests. |
| Compose for local work; Kustomize for deployment | Compose gives one-command local startup. Kubernetes manifests keep desired state declarative; environment overlays separate staging from production. |
| Argo CD for GitOps | Argo CD continuously reconciles the staging directory in Git; production has a separate manual sync/promotion. This is GitOps without requiring a hosted cluster from this repository. |
| PostgreSQL StatefulSet + PVC | Kubernetes retains state independently of the pod. For a real multi-user production service, a managed database and tested off-site backups are preferable to an in-cluster single replica. |
| Prometheus + Grafana | The API exposes request count/latency and database reachability. Prometheus scrapes those signals; the provisioned dashboard and alert rules make availability/error/latency goals visible. |
| GitHub Actions + GHCR | CI validates code and images. Version tags publish images with build provenance/SBOM, then create a staging desired-state PR. GHCR replaces a self-hosted registry for this small project. |

## Trust boundaries and secrets

Browser requests enter through Nginx; the Go API validates bearer JWTs for
protected operations. The database is not exposed as a pod service outside its
namespace in Kubernetes. Local Compose binds ports for developer access only.

`.env` is ignored by Git. `.env.example` contains placeholders, not credentials.
The backend refuses a missing or too-short JWT key at startup. Kubernetes
credentials are referenced by Secret name and are not checked into manifests.
The `init.sql` file is a development bootstrap fixture; it is not a production
migration strategy.

## Known limitations

- PostgreSQL has one replica in the Kubernetes examples; HA and point-in-time
  recovery require an external database/backup service.
- WebSocket fan-out is in process. Keep one API replica unless a shared
  pub/sub adapter is introduced.
- The current PostgreSQL dump is the bootstrap fixture; ongoing schema changes
  should move to versioned, forward-only migrations before regular releases.
- TLS termination, domain ingress, rate limiting, and external alert delivery
  are cluster/platform responsibilities rather than bundled local services.
