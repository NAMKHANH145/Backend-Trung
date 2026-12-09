# Paper backend slice — what the new backend is, and what the paper runs

The backend submodule is the full IoT platform server (~55k LOC non-test Go
in 23 `internal/` packages, plus the Supabase/proxy/media deployment). The
CLOUD-3 paper studies one gateway CPU scheduler; its evidence path needs
exactly one backend function: **MQTT telemetry ingress → durable Postgres
commit → application-level commit ACK back to the gateway**
(`gateways/<gw>/acks/<message_id>`, five-field `CommitACK` DTO).

## Binaries in `src/cmd/`

| Binary | Role | Paper? |
|---|---|---|
| `cmd/cloud3` | Data-path only: ingress + Postgres commit + post-commit ACK + `/healthz`/`/readyz` | **Yes — this is the paper backend** |
| `cmd/server` | Full monolith: HTTP API, auth, digital twin, media, websockets, credentials | No (upstream platform) |
| `cmd/gateway` | Synthetic telemetry producer with SQLite outbox (simulator) | No (test harness on gateway side) |
| `cmd/mosquitto-auth-init`, `cmd/mosquitto-reloader`, `cmd/mosquitto-credential-controller` | Broker DynSec provisioning | No (full-stack broker management) |
| `cmd/paperload` | Paper-era load tooling | Legacy notebooks only |

`cmd/cloud3` (260 lines) imports only `config`, `database`, `mqttingress`,
`telemetry` directly. Note the monolithic `internal/config` package still
imports the other subsystems, so the slim binary's transitive closure is
15 internal packages; a true code-level trim would require splitting
`config` upstream and is intentionally not done here.

## Cut list (deployment-level, this slice)

`docker-compose.paper.yml` runs only:

- `postgres` (TimescaleDB image, fresh volume, `./migrations` as initdb),
- `mosquitto` (single TLS listener 8883, password file, **no DynSec**),
- `backend-paper` (Dockerfile target `paper` → `cmd/cloud3`).

Cut from the paper deployment (still in the repo for the platform team):
nginx, frpc, Supabase (auth/envoy/storage/role-provisioner/compat),
stage8 media upload/playback, cloudflared, the full `cmd/server` backend
service, mosquitto credential-controller/reloader/auth-init services.

Not cut: any Go source. Deleting packages (`media*`, `digitaltwin`,
`httpserver`, `usermanagement`, …) would break `cmd/server` and diverge
from upstream; the paper slice is achieved by *running* `cmd/cloud3` only.

## Run it

```bash
cp .env.paper.example .env.paper   # set POSTGRES_PASSWORD
# TLS certs for config/mosquitto/certs (ca.crt, server.crt, server.key):
#   scripts/gen-certs.sh   (operator tool; see its header warnings)
docker compose -f docker-compose.paper.yml --env-file .env.paper up -d --build
curl http://127.0.0.1:18080/healthz   # backend-paper
# gateway/loadgen connect to ssl://127.0.0.1:8883 with user gateway/gateway
# (config/passwd-paper; backend uses backend/paper-backend-pass)
docker compose -f docker-compose.paper.yml --env-file .env.paper down -v
```

## Limits that still bind the paper path

- `TELEMETRY_MAX_SAMPLES_PER_MESSAGE` default is now 16384 in
  `docker-compose.yml`; the paper compose sets it explicitly. The payload
  cap `MQTT_MAX_PAYLOAD_BYTES` (262144 in the paper compose) binds before
  the sample cap for large JSON batches.
- Broker port 8883 collides with the full stack if both run on one host;
  stop the full stack first or edit the published port.
- Fresh-volume initdb applies `./migrations`; existing volumes need
  `scripts/run-migrations.sh` (the full stack's `application-migrations`
  service) — the paper compose intentionally has no upgrade path.
