# Paper backend — trimmed fork: only the data path remains

This submodule is now a **paper-only fork** of the upstream IoT platform
backend. The upstream monolith (~55k LOC non-test Go in 23 `internal/`
packages plus test code, Supabase, media and admin stacks) was cut down to
the one flow the CLOUD-3 paper measures:

**MQTT telemetry ingress → durable Postgres commit → commit ACK**
(`gateways/<gw>/acks/<message_id>`, five-field `CommitACK`).

The ACK is **not** optional: it is the paper's "acknowledgement in the
loop" condition. The gateway counts earned utility only from ACKs, and the
blind B6 test's ACK cells are measured through this path. Removing it
would invalidate the envelope claim, so it stays by design.

## What remains

| Piece | Contents |
|---|---|
| `cmd/cloud3` | The only binary: ingress transport, Postgres repository, ACK publisher, `/healthz` + `/readyz` |
| `internal/config` | Trimmed loader: database pool, server port, shutdown, MQTT ingress block only |
| `internal/database` | pgx pool opener |
| `internal/mqttingress` | Transport (Paho), queue/shaper, dedup, microbatching, ACK publish after commit |
| `internal/telemetry` | Batch decode/validate, Postgres persistence (ledger/temporal/reported-state/resources), commit-ACK DTO. HTTP history query/service/repository removed as dead code (no remaining callers after the httpapi trim) | Twin entity IDs (`urn:ngsi-ld:...`) are inlined string joins — the twin *tables* are still part of the DB schema the ingress validates against |
| `internal/gateway` | Identifier validation only (provisioning/admin/inventory and the Postgres availability classifier removed with the history API) |
| `internal/metrics` | Histogram/counter types used by ingress/telemetry |

Transitive closure of `cmd/cloud3` is exactly these 6 packages.
`go.mod` shrank from 59 to 20 lines after `go mod tidy`.

## What was removed

- Binaries: `cmd/server` (full monolith), `cmd/gateway` (simulator),
  `cmd/mosquitto-*` (DynSec provisioning), `cmd/paperload`.
- Packages: `auth`, `digitaltwin` (+mapper, IDs inlined), `httpapi`,
  `httpserver`, `media`, `mediaworker`, `mediaprotocol`, `mediastorage`,
  `mqttcontrol`, `mqttcredential`, `mqttmedia`, `telemetryws`,
  `paperload`, `gatewaysim`, `mosquittoreload`, `usermanagement`.
- Deployment: Supabase (auth/envoy/storage/roles), nginx, frpc,
  cloudflared, stage8 media services, DynSec broker setup. The remaining
  `docker-compose.yml` is the paper stack only (Postgres + one Mosquitto
  with password file + `backend-paper`); `Dockerfile` builds only
  `cmd/cloud3` (target `paper`, also the default/last stage).
- Scripts: upstream feature test suites (`test-stage*`, `test-task*`,
  `test-paper-*`, `paper_p8_*`), media/admin/bootstrap helpers, Envoy/nginx
  and DynSec broker configs. Kept: `gen-certs.sh`, `run-migrations.sh`,
  `backup-db.sh`, and `scripts/sql/` trimmed to the verify/preflight/
  rollback files for the retained migrations (000008/000009/000020/000025/
  000026), each exercised against a fresh trimmed database.

## What deliberately remains

- `migrations/`: trimmed to the 9 files the retained code needs
  (000001–000002 base+twin, 000006 gateway ownership, 000008 hardening,
  000009 tracking baseline, 000020 telemetry provenance, 000024 ledger
  timestamp, 000025–000026 telemetry FK/index cleanup), applied wholesale
  by Postgres initdb on a fresh volume. Supabase role/compat/seed,
  MQTT-credential (000010–000019), admin/membership, sensor-control,
  stage6/stage8 migrations were removed; predecessor checks in
  000009/000020/000024 adjusted accordingly. Verified on a fresh
  TimescaleDB volume plus an end-to-end run (loadgen → gatewayingest →
  this backend → Postgres rows + ACKs). Removed files remain in Git
  history on the pre-trim commits. Extra tables created by 000001/000002
  (`profiles`, `user_gateways`, `media_objects`, `twin_commands`,
  `twin_outbox`) stay as harmless FK targets.
- `docs/`: trimmed to this file plus `protocols/mqtt-v1.md` (uplink topics,
  telemetry batch, commit-ACK contract). All upstream stage/client/dynsec
  documentation was removed from the worktree; it remains in Git history
  on the pre-trim commits.
- Twin tables in the schema: ingress resource-graph checks still read
  `twin_entities/twin_states/twin_relationships`.

## Run it

```bash
cp .env.example .env.paper   # set POSTGRES_PASSWORD
# TLS certs in config/mosquitto/certs (ca.crt, server.crt, server.key):
#   scripts/gen-certs.sh
docker compose --env-file .env.paper up -d --build
curl http://127.0.0.1:18080/healthz
# gateway/loadgen: ssl://127.0.0.1:8883, user gateway/gateway
# (config/passwd-paper; backend uses backend/paper-backend-pass)
docker compose --env-file .env.paper down -v
```

## Limits that still bind

- `TELEMETRY_MAX_SAMPLES_PER_MESSAGE` default 16384;
  `MQTT_MAX_PAYLOAD_BYTES=262144` in the paper compose binds first for
  large JSON batches.
- Broker port 8883 collides with any other Mosquitto on the host.
- Fresh-volume initdb applies all migrations; existing volumes need
  `scripts/run-migrations.sh`.
- This fork diverges from upstream `cloud3-develop`: pulling upstream
  backend changes requires re-applying the trim, not a plain merge.
