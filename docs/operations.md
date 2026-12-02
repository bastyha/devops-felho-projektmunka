# Fejlesztés és üzemeltetés

## Reprodukálható helyi futtatás

```sh
cp .env.example .env
# Set DB_PASSWORD and SECRET_KEY=$(openssl rand -hex 32);
# set a separate GRAFANA_ADMIN_PASSWORD before enabling monitoring.
docker compose up --build -d
docker compose ps
curl -fsS http://localhost:8080/healthz
curl -fsS http://localhost:8080/readyz
```

`/healthz` is process liveness; `/readyz` checks PostgreSQL and returns 503 when
the database cannot be reached. Compose waits for database health before
starting the backend and for backend readiness before starting the frontend.
The PostgreSQL image is pinned to the 16.13 Alpine variant to match the
supplied dump with a minimal runtime package set. Alpine's `su-exec` provides
the entrypoint's privilege drop in place of the bundled Go-based `gosu`; the
sanitized root filesystem is copied into a fresh image stage so the discarded
binary is not retained in an earlier layer. The entrypoint runs `init.sql` only
for an empty named volume.

Useful commands:

```sh
docker compose logs -f backend
docker compose --profile observability up --build -d
docker compose down                 # retain named volumes
docker compose down -v              # remove local database and monitoring data
```

Grafana: `http://localhost:3000`; Prometheus: `http://localhost:9090`; the
provisioned **Gardener service health** dashboard shows HTTP availability,
status rates, p95 latency, server errors, and PostgreSQL connectivity.

## Automated checks and release flow

Pull requests run Go tests (including the PostgreSQL-backed API journey),
`go vet`, frontend lint/build, and npm dependency audit. The supply-chain job
scans the source for secrets, scans source and built images for critical
vulnerabilities/misconfiguration, and uploads CycloneDX SBOM artifacts.

Pushing a `v*` tag (for example `git tag v1.0.0 && git push origin v1.0.0`)
runs the same validation, publishes versioned backend,
frontend and database images to GHCR with BuildKit provenance and SBOM metadata,
then opens a PR updating all staging image tags. Merge the reviewed PR to make
the staging directory in Git the desired state. The Argo CD staging application
auto-syncs and self-heals from that directory. Production has a separate
namespace and Argo CD application with automated sync disabled; promote only
after staging verification by updating its three image tags and reviewing the
production PR. Use immutable release tags; do not deploy `latest`.

The workflow requires the repository's GHCR packages to be available to the
cluster. For private packages, provision an `imagePullSecret` through the
cluster's secret manager; never commit registry credentials.

## Declarative Kubernetes setup

1. Install a Kubernetes cluster with a default `ReadWriteOnce` StorageClass and
   Argo CD. Configure the repository's GHCR packages as public or provision
   cluster pull credentials.
2. Create secrets in each target namespace before syncing:

   ```sh
   kubectl create namespace gardener-staging
   kubectl create secret generic gardener-secrets \
     --namespace gardener-staging \
     --from-env-file=/secure/path/gardener-staging-secrets.env
   ```

   The env file contains `DB_PASSWORD` and a separately generated
   `SECRET_KEY` (at least 32 characters). Repeat in `gardener-production` with
   distinct credentials. Keep that file outside the repository and restrict
   its permissions.
3. Install the Argo CD applications:

   ```sh
   kubectl apply -f deploy/argocd/applications.yaml
   ```

   Staging auto-syncs; production is manually synchronized in Argo CD after
   its desired image tags have been reviewed.
4. Inspect the rendered state without applying it:

   ```sh
   kubectl kustomize deploy/overlays/staging
   kubectl kustomize deploy/overlays/production
   ```

The `deploy/base` manifests define API/UI Deployments, health probes, resource
bounds, non-root security contexts, an internal PostgreSQL StatefulSet and
PVC. The overlays isolate namespaces and image versions. Secrets are external
to Kustomize by design.

## Backup and tested restore

Create a consistent PostgreSQL custom-format backup while the local Compose
stack is running:

```sh
scripts/backup.sh
```

Backups are written under the ignored `backups/` directory. Keep an encrypted
copy outside the host for real deployments. Validate the archive without
touching the live database:

```sh
scripts/restore-test.sh backups/gardener-<timestamp>.dump
```

The script starts a disposable PostgreSQL 16.13 container, restores the archive,
checks that user/post tables can be queried, and removes only that named
temporary container. A successful run prints `Restore validation passed`.
For an actual recovery, stop writes, restore into a fresh PostgreSQL volume,
verify API readiness and a diary read, then switch the service to the recovered
database. Never overwrite the only backup or test by dropping the live volume.

## Observability and SLI/SLO

The backend publishes Prometheus `http_requests_total`,
`http_request_duration_seconds`, and `database_up` metrics. Prometheus samples
every 15 seconds. The dashboard and alert rules are versioned in `monitoring/`.
Container stdout/stderr is available through `docker compose logs`; Nginx
access logs go to stdout and errors to stderr.

Operational objectives for the class-sized service:

- **Availability SLI:** non-5xx HTTP requests / all HTTP requests, over a
  rolling 7-day window. **SLO:** at least 99.5%.
- **Latency SLI:** 95th percentile of request duration. **SLO:** under 1s over
  a rolling 7-day window.
- **Data recovery objective:** target RPO 24 hours with a daily backup;
  recovery time is measured by the restore drill rather than assumed.

Prometheus retains 15 days locally. The dashboard evaluates seven-day
availability and latency; alerts flag an SLO breach, sustained database
unavailability, a short-window 5xx ratio over 5%, and p95 latency above one
second. The local Compose stack proves metric collection and dashboard
rendering; it is not a claim of production-grade availability. Daily backup
scheduling and alert delivery require an operator-configured scheduler and
Alertmanager receiver.

## Rollback

Application images are immutable tags, and Kubernetes Deployments retain
previous ReplicaSets. For GitOps rollback, revert the staging/production
desired-state commit (or restore the previous image tags in a reviewed commit);
Argo CD reconciles the previous image version. Inspect rollout status and
`/readyz` after rollback. Database schema changes must remain backward
compatible with the previous app image; the current project uses a bootstrap
dump and does not yet have automated schema migrations.

Enable the repository setting that allows GitHub Actions to create pull
requests; the release workflow uses the short-lived `GITHUB_TOKEN` with
repository-scoped `contents` and `pull-requests` permissions.
