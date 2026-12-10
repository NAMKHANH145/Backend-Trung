# Paper backend — trimmed fork (data path only)

Fork của upstream IoT platform backend, đã cắt còn đúng luồng mà paper
CLOUD-3 đo: **MQTT telemetry ingress → Postgres commit → commit ACK**
(`gateways/<gw>/acks/<message_id>`). Binary duy nhất: `cmd/cloud3`
(`src/cmd/cloud3`). Mô tả cắt giảm, phần còn lại và giới hạn:
[`docs/PAPER-BACKEND-SLICE.md`](docs/PAPER-BACKEND-SLICE.md).
Hợp đồng topic/ACK: [`docs/protocols/mqtt-v1.md`](docs/protocols/mqtt-v1.md)
(phần uplink + commit ACK).

## Chạy paper stack

```bash
cp .env.example .env.paper   # đặt POSTGRES_PASSWORD
# TLS certs trong config/mosquitto/certs (ca.crt, server.crt, server.key):
scripts/gen-certs.sh
docker compose --env-file .env.paper up -d --build
curl http://127.0.0.1:18080/healthz
# gateway/loadgen dùng ssl://127.0.0.1:8883, user gateway/gateway
docker compose --env-file .env.paper down -v
```

Thành phần: Postgres (15432) + Mosquitto TLS (8883) + `backend-paper`
(18080). Gateway/sensor phải được seed trong DB trước (bảng `gateways`,
`sensors`, twin entities/relationships) — xem mục "Run it" và giới hạn
trong slice doc.

## Build / test

```bash
cd src && go build ./... && go test ./...
```

Fork này lệch khỏi upstream `cloud3-develop`: pull thay đổi upstream cần
re-apply phần trim, không merge thẳng.
