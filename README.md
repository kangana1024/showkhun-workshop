# Showkhun IoT Platform — Workshop Monorepo

แพลตฟอร์ม IoT แบบครบวงจร (end-to-end) สำหรับ workshop — ตั้งแต่ sensor ส่งข้อมูลขึ้นมา
ผ่าน MQTT, ประมวลผลและจัดเก็บด้วย backend Go + Fiber, เก็บ time-series ใน InfluxDB,
ไปจนถึง mobile app และ admin panel

repository นี้เป็น **monorepo** เพื่อให้เห็นภาพรวมทั้งระบบในที่เดียว เปิด editor ครั้งเดียว
เห็นทุก service โดยใน step แรกนี้เราวาง **foundation** ของระบบ ได้แก่ backend skeleton
(Go + Fiber) และ infrastructure (MongoDB, Mosquitto, InfluxDB, Telegraf) ที่รันได้จริง

---

## สถาปัตยกรรม (Architecture)

ระบบออกแบบเป็นแบบ **Event-Driven** มี service หลักดังนี้

```
  ┌──────────┐   MQTT    ┌────────────┐         ┌──────────────────────┐
  │ Devices   │──────────▶│ Mosquitto  │────────▶│  Backend (Go + Fiber) │
  │ (Sensors) │  1883     │  (Broker)  │         │  - REST API           │
  └──────────┘            └─────┬──────┘         │  - MQTT handler       │
        ▲                       │                │  - WebSocket hub      │
        │ command               │                └──────────┬───────────┘
        │                       ▼ subscribe                  │
        │                 ┌────────────┐                     │ CRUD
        │                 │  Telegraf  │                     ▼
        │                 └─────┬──────┘            ┌──────────────────┐
        │                       │ write             │     MongoDB       │
        │                       ▼                   │ (device registry, │
        │                 ┌────────────┐            │  users, configs)  │
        │                 │  InfluxDB  │            └──────────────────┘
        │                 │(time-series)│
        │                 └────────────┘
        │                       │ query
        └───────────────────────┴─────────────▶  Frontend (mobile + admin)
```

| ส่วนประกอบ | หน้าที่ |
|-----------|---------|
| **Backend (Go + Fiber)** | REST API, WebSocket hub, MQTT handler, business logic |
| **MongoDB** | Device registry, users, device groups, alert rules, command log |
| **Mosquitto (MQTT)** | Message broker สำหรับ device ↔ cloud (pub/sub) |
| **InfluxDB** | จัดเก็บ time-series ของ sensor telemetry |
| **Telegraf** | Agent ดูดข้อมูลจาก MQTT → เขียนลง InfluxDB |

รายละเอียด data flow / communication patterns (REST vs MQTT vs WebSocket) จะถูกขยาย
ในแต่ละ step ของ workshop

---

## โครงสร้างโปรเจกต์ (Project Structure)

```
showkhun-workshop/
├── backend/                      # Go + Fiber API server
│   ├── cmd/
│   │   └── server/               # main entry point + graceful shutdown
│   ├── internal/
│   │   ├── config/               # โหลด config จาก env ด้วย Viper (+ Mongo settings)
│   │   ├── logger/               # zap structured logger
│   │   ├── middleware/           # request logger (zap)
│   │   ├── health/               # /healthz (พร้อม dependency checks) และ /api/v1/ping
│   │   ├── database/             # MongoDB connection + pooling + ping
│   │   ├── model/                # domain entities (Device, User, Group, AlertRule)
│   │   ├── validate/             # shared validator (go-playground/validator)
│   │   ├── repository/           # persistence interfaces + MongoDB impl (mongo/)
│   │   ├── service/              # business logic (device CRUD, sensor ingest) + tests
│   │   ├── handler/              # thin HTTP handlers (device + sensor routes)
│   │   ├── httpx/                # shared JSON error/list envelope helpers
│   │   ├── ratelimit/            # per-device token-bucket rate limiter + tests
│   │   ├── mqtt/                 # Paho client: telemetry subscribe + command publish + tests
│   │   ├── ws/                   # WebSocket hub (rooms, fan-out, heartbeat) + tests
│   │   └── server/               # ประกอบ Fiber app + middleware + routes
│   ├── Dockerfile                # multi-stage build → distroless
│   ├── .env.example
│   ├── go.mod
│   └── go.sum
├── infra/                        # Infrastructure (development)
│   ├── docker-compose.yml        # MongoDB, Mosquitto, InfluxDB, Telegraf
│   ├── mosquitto/mosquitto.conf  # broker config (anonymous, dev only)
│   ├── telegraf/telegraf.conf    # MQTT consumer → InfluxDB v2
│   └── .env.example
├── Makefile                      # คำสั่งสำหรับงานที่ใช้บ่อย
├── .gitignore
└── README.md
```

---

## สิ่งที่ต้องมีก่อน (Prerequisites)

| เครื่องมือ | เวอร์ชันที่ใช้ทดสอบ |
|-----------|--------------------|
| Go        | 1.26.x (โมดูลกำหนด `go 1.25`) |
| Docker    | 29.x |
| Docker Compose | v5.x (`docker compose`) |

> หมายเหตุ: backend ใช้ Go module directive `go 1.25` (ยกขึ้นจาก 1.24 เพราะ
> `go-playground/validator/v10` ต้องการ Go 1.25 ขึ้นไป) ซึ่งทำงานได้กับ Go 1.25 ขึ้นไป

---

## เริ่มใช้งาน (Getting Started)

### 1. เตรียม environment variables

```bash
cp infra/.env.example infra/.env
cp backend/.env.example backend/.env
```

ปรับค่าใน `infra/.env` และ `backend/.env` ตามต้องการ (ค่า default ใช้ได้เลยสำหรับ local)

### 2. รัน infrastructure แล้วตามด้วย backend

```bash
make up      # docker compose up -d (MongoDB, Mosquitto, InfluxDB, Telegraf)
make run     # รัน Go API server ที่ http://localhost:3000
```

ทดสอบว่า server ทำงาน

```bash
curl http://localhost:3000/healthz
# {"status":"ok","service":"showkhun-iot-platform","version":"0.2.0",
#  "dependencies":{"mongodb":"ok"}, ...}

curl http://localhost:3000/api/v1/ping
# {"message":"pong","service":"showkhun-iot-platform", ...}
```

> `/healthz` ตอนนี้ตรวจ MongoDB ด้วย — ถ้า Mongo ล่ม จะตอบ HTTP 503 พร้อม
> `"status":"degraded"` เพื่อให้ orchestrator แยก "process ขึ้น" กับ "พร้อมรับ traffic" ได้

ปิด infrastructure เมื่อใช้งานเสร็จ

```bash
make down
```

### คำสั่ง Makefile ที่มีให้

| คำสั่ง | ทำอะไร |
|--------|--------|
| `make up`     | start infrastructure stack |
| `make down`   | stop และลบ stack |
| `make logs`   | tail logs ของทุก service |
| `make ps`     | ดูสถานะ container |
| `make config` | validate / render docker compose config |
| `make run`    | รัน backend API server |
| `make build`  | compile backend |
| `make tidy`   | `go mod tidy` |
| `make test`   | รัน backend tests |
| `make vet`    | `go vet` |
| `make fmt`    | จัด format โค้ด |
| `make seed-admin ADMIN_EMAIL=.. ADMIN_PASSWORD=..` | สร้าง admin คนแรก (ทำงานเมื่อยังไม่มี user) |

---

## Device API (REST)

CRUD สำหรับ device registry อยู่ภายใต้ `/api/v1/devices` (handler → service → repository)
ทุก response ใช้ envelope เดียวกัน: สำเร็จ `{"data": ...}`, error `{"error":{"code","message"}}`

| Method | Path | ทำอะไร |
|--------|------|--------|
| `POST`   | `/api/v1/devices`            | สร้าง device ใหม่ (ออก ingestion token ให้อัตโนมัติ) |
| `POST`   | `/api/v1/devices/bulk`       | สร้างหลายตัวพร้อมกัน (unordered; ข้ามตัวที่ device_id ซ้ำ) |
| `GET`    | `/api/v1/devices`            | list + filter + sort + pagination |
| `GET`    | `/api/v1/devices/:id`        | ดึง device ตาม id |
| `PUT`    | `/api/v1/devices/:id`        | แก้ไข (เฉพาะ field ที่ส่งมา) |
| `PATCH`  | `/api/v1/devices/:id/status` | อัปเดตเฉพาะ status |
| `DELETE` | `/api/v1/devices/:id`        | ลบ device |

Query parameters ของ list: `status`, `type`, `group_id`, `enabled`, `tags`
(คั่นด้วย comma, match แบบ AND), `search` (ค้น name/device_id แบบ case-insensitive
และ escape regex ให้แล้ว), `sort` (เช่น `name` หรือ `-created_at`), `limit`
(สูงสุด 100), `offset`

```bash
# สร้าง device
curl -X POST http://localhost:3000/api/v1/devices \
  -H 'Content-Type: application/json' \
  -d '{"device_id":"sensor-temp-001","name":"Temp Sensor","type":"temperature_humidity","tags":["critical"]}'

# list เฉพาะ type motion เรียงตามชื่อ
curl "http://localhost:3000/api/v1/devices?type=motion&sort=name&limit=20"
```

---

## Sensor Ingestion API (REST → InfluxDB)

ส่ง sensor telemetry เข้าระบบผ่าน `/api/v1/sensors` แล้ว backend จะ validate กับ
device registry (MongoDB), เติม tag (`device_id`, `device_type`, `group_id`) ให้
อัตโนมัติ แล้วเขียนลง InfluxDB measurement `sensor_data`

| Method | Path | ทำอะไร |
|--------|------|--------|
| `POST` | `/api/v1/sensors/data`       | ส่งค่าทีละ reading |
| `POST` | `/api/v1/sensors/data/batch` | ส่งหลาย readings พร้อมกัน (validate ทั้งชุดก่อนเขียน) |

- `fields` = ค่าตัวเลขที่วัดได้ (เก็บเป็น Influx fields), `tags` = label ที่ cardinality
  ต่ำ (เก็บเป็น Influx tags) — แยกตามหลัก time-series ที่ถูกต้อง
- มี **per-device rate limiting** (token bucket): แต่ละ device ส่งได้ไม่เกิน
  `APP_INGEST_RATE_LIMIT` ครั้งต่อ `APP_INGEST_RATE_WINDOW` มิฉะนั้นตอบ HTTP 429
  โดย device แต่ละตัวมี bucket แยกกัน
- device ที่ไม่ได้ลงทะเบียน → 404, device ที่ถูก disable → 403

```bash
# ส่งค่าเดียว
curl -X POST http://localhost:3000/api/v1/sensors/data \
  -H 'Content-Type: application/json' \
  -d '{"device_id":"sensor-temp-001","fields":{"temperature":25.5,"humidity":60.2},"tags":{"location":"room-a"}}'

# ส่งเป็น batch
curl -X POST http://localhost:3000/api/v1/sensors/data/batch \
  -H 'Content-Type: application/json' \
  -d '{"readings":[{"device_id":"sensor-temp-001","fields":{"temperature":26}}]}'
```

---

## Sensor Query API (InfluxDB → REST)

อ่าน time-series กลับออกมาผ่าน Flux query API ของ InfluxDB 2.x ทุก query ถูก
**bound** ด้วย ceiling จาก config (ช่วงเวลามองย้อนหลังสูงสุด, จำนวน row สูงสุด)
และทุก identifier (device_id, field, measurement, bucket) ถูกส่งเป็น **Flux
query parameter** ไม่เคย interpolate ลงใน query string โดยตรง — กัน Flux injection

| Method | Path | ทำอะไร |
|--------|------|--------|
| `GET` | `/api/v1/devices/:id/readings` | อ่าน readings ของ device หนึ่งตัว (`:id` = device_id) — validate กับ registry ก่อน |
| `GET` | `/api/v1/sensors/query`        | query แบบ generic ทั้ง bucket (filter ด้วย `device_id`/`field` ได้) |

Query parameters: `range` (เช่น `24h`, `7d`→ใช้ `168h`; default = max range,
clamp ที่ `APP_INFLUX_MAX_QUERY_RANGE`), `window` (เปิด downsampling เป็น bucket
เวลาเท่าๆ กัน), `aggregate` (`mean|max|min|sum|last|first|count` — ต้องมี `window`),
`field`, `device_id` (เฉพาะ `/sensors/query`), `measurement`, `limit`
(clamp ที่ `APP_INFLUX_MAX_QUERY_POINTS`), `source` (`downsampled` เพื่ออ่านจาก
bucket aggregate; ค่าอื่นใช้ raw bucket — เลือก bucket ตามอำเภอใจไม่ได้)

```bash
# readings ดิบของ device ย้อนหลัง 6 ชั่วโมง
curl "http://localhost:3000/api/v1/devices/sensor-temp-001/readings?range=6h&field=temperature&limit=200"

# downsample ค่าเฉลี่ยรายชั่วโมง 24 ชั่วโมงล่าสุด
curl "http://localhost:3000/api/v1/devices/sensor-temp-001/readings?range=24h&window=1h&aggregate=mean"

# generic query ทั้ง measurement
curl "http://localhost:3000/api/v1/sensors/query?range=1h&device_id=sensor-temp-001"
```

response: `{"data":[{"time","field","value","tags":{...}}, ...],"meta":{...}}`
โดย `meta` echo ค่าที่ถูก clamp จริง (range/window/limit) กลับมาให้เห็น

> backend สร้าง bucket + retention ให้อัตโนมัติตอน startup (raw bucket
> `APP_INFLUX_BUCKET` retention `APP_INFLUX_RAW_RETENTION`, downsample bucket
> `APP_INFLUX_DOWNSAMPLE_BUCKET` retention `APP_INFLUX_DOWNSAMPLE_RETENTION`) —
> ปิดได้ด้วย `APP_INFLUX_ENSURE_BUCKETS=false` ถ้า token เป็น read-only
> ส่วน `/healthz` ตรวจ readiness ของ InfluxDB (ตอบ 503 ถ้าต่อไม่ได้)

---

## MQTT (telemetry + commands)

backend เชื่อมกับ Mosquitto ผ่าน Paho client (auto-reconnect, re-subscribe ทุกครั้ง
ที่ต่อใหม่) โดย telemetry ที่เข้ามาทาง MQTT จะวิ่งผ่าน **ingestion path เดียวกัน**
กับ REST API (validate กับ registry แล้วเขียนลง InfluxDB)

| ทิศทาง | Topic | หมายเหตุ |
|--------|-------|----------|
| Device → backend | `devices/{device_id}/telemetry` | backend subscribe `devices/+/telemetry` (QoS ตาม config); device_id เอามาจาก topic เสมอ |
| backend → Device | `devices/{device_id}/command`   | publish จาก `POST /api/v1/devices/:id/commands` |

```bash
# device ส่ง telemetry ขึ้นมา
mosquitto_pub -h localhost -p 1883 -q 1 \
  -t "devices/sensor-temp-001/telemetry" \
  -m '{"fields":{"temperature":31.4,"humidity":55},"tags":{"location":"room-a"}}'

# สั่ง command ไปยัง device (backend จะ publish ไป devices/sensor-temp-001/command)
curl -X POST http://localhost:3000/api/v1/devices/<id>/commands \
  -H 'Content-Type: application/json' \
  -d '{"action":"reboot","payload":{"delay":5}}'
```

> ตั้ง `APP_MQTT_ENABLED=false` เพื่อรันแบบ REST-only (ไม่ต่อ broker)

---

## Telegraf Pipeline (MQTT → InfluxDB, config-only)

`infra/telegraf/telegraf.conf` เป็น ingestion path แบบ **config-driven** ที่ทำงาน
คู่ขนานกับ Go backend โดยใช้ `inputs.mqtt_consumer` subscribe `devices/+/telemetry`,
parse payload เดียวกับ backend ด้วย `json_v2`, ผ่าน processor (rename → converter →
enum) แล้วเขียนลง InfluxDB v2

| สิ่งที่ทำ | รายละเอียด |
|-----------|------------|
| Input | `mqtt_consumer` topic `devices/+/telemetry`, QoS 1 |
| Topic parsing | ดึง `device_id` จาก segment ที่ 2 ของ topic เป็น tag |
| json_v2 | `fields.*` → InfluxDB fields (numeric), `tags.{location,zone,unit,source}` → tags (optional ทุกตัว) |
| Processor `rename` | `raw_telemetry` → measurement `telegraf_sensor_data` |
| Processor `converter` | coerce ทุก field เป็น float กัน type ขัดกัน |
| Processor `enum` | normalise tag `source` เป็นค่า enum ที่เสถียร |
| Output | `influxdb_v2` bucket `${INFLUX_BUCKET}` (gzip) |

### ทำไม measurement แยก (กัน double-write)

Go backend ก็ subscribe `devices/+/telemetry` และเขียน measurement `sensor_data`
อยู่แล้ว ถ้า Telegraf เขียน `sensor_data` ตัวเดียวกัน → ข้อมูลจะถูกเก็บ **ซ้ำสองรอบ**
เพื่อให้รันทั้งสอง path พร้อมกันได้ใน workshop โดยไม่ชนกัน Telegraf จึงเขียน
measurement ของตัวเองคือ **`telegraf_sensor_data`** (bucket เดียวกัน) — สอง path
เป็นแบบ "เพิ่มเข้ามา" ไม่ใช่ "ซ้ำ" เทียบกันได้ตรงๆ

> production ให้เลือก **canonical writer ตัวเดียว**: ใช้ Telegraf อย่างเดียว →
> ตั้ง `APP_MQTT_ENABLED=false` (และจะ rename measurement กลับเป็น `sensor_data`
> ก็ได้); ใช้ backend อย่างเดียว → ไม่ต้องรัน service Telegraf
> (backend ให้ registry validation + rate limit + WebSocket fan-out; Telegraf ให้
> pipeline แบบ config ล้วนไม่ต้องเขียน code)

```bash
# ทดสอบ pipeline: ยิง MQTT แล้วรอ flush (~12s) แล้ว query กลับ
mosquitto_pub -h localhost -p 1883 -q 1 -t "devices/sensor-temp-001/telemetry" \
  -m '{"fields":{"temperature":27.7,"humidity":48},"tags":{"location":"room-a"}}'

docker exec showkhun-influxdb influx query --org showkhun \
  --token "$INFLUX_TOKEN" \
  'from(bucket:"iot_workshop") |> range(start:-10m)
     |> filter(fn:(r)=> r._measurement=="telegraf_sensor_data")'
```

---

## WebSocket (live fan-out)

client เปิด WebSocket ไปที่ `ws://<host>/api/v1/ws` แล้ว subscribe เป็น "room"
ต่อ device หรือ group เมื่อมี sensor data ใหม่เข้าระบบ (ผ่าน REST หรือ MQTT)
backend จะ fan-out ข้อความ `sensor_data` ไปยังทุก client ที่ subscribe room นั้น

- **rooms:** `device:{device_id}` หรือ `group:{group_id}` (จำกัด prefix เพื่อความ
  ปลอดภัย client subscribe room ภายในเองไม่ได้)
- **hub pattern:** goroutine เดียวเป็นเจ้าของ state ทั้งหมด (รายชื่อ client + room);
  client ที่ช้าจน buffer เต็มจะถูกตัดทิ้งเพื่อไม่ให้ block การ fan-out คนอื่น
- **heartbeat:** server ส่ง ping เป็นระยะและตัด connection ถ้าไม่ได้ pong กลับภายใน timeout

ข้อความที่ client ส่งเพื่อจัดการ subscription (JSON):

```json
{ "action": "subscribe",   "room": "device:sensor-temp-001" }
{ "action": "unsubscribe", "room": "group:<group_id>" }
```

ข้อความที่ server ส่งออก (broadcast):

```json
{ "type": "sensor_data", "room": "device:sensor-temp-001",
  "payload": { "device_id": "sensor-temp-001", "fields": {"temperature":27.7},
               "timestamp": "2026-..." } }
```

---

## Alerting (Go engine)

alert engine เขียนด้วย Go ทำงานใน **ingestion path เดียวกัน** กับ REST + MQTT
ทุก reading ที่เข้ามาจะถูก evaluate กับ rule ที่ enabled (scope ตาม device หรือ
global) ถ้าเข้าเงื่อนไขและไม่ติด cooldown จะบันทึก `alert_history` (Mongo, มี TTL
index ลบ record เก่าอัตโนมัติ) แล้ว dispatch notification ผ่าน Webhook
(Slack-compatible JSON) ที่อยู่หลัง interface — เพิ่ม channel อื่น (email ฯลฯ) ได้

rule 3 แบบ:

| Type | เงื่อนไข | field ที่ใช้ |
|------|----------|-------------|
| `threshold` | metric เทียบ operator (`gt/gte/lt/lte/eq/neq`) กับ value | `metric`, `operator`, `value` |
| `offline`   | gap ระหว่าง reading เกิน window → device เงียบ | `offline_after_seconds` |
| `anomaly`   | z-score ของ metric เทียบ baseline เกิน threshold | `metric`, `zscore_threshold` |

CRUD ที่ `/api/v1/alert-rules`:

| Method | Path | ทำอะไร |
|--------|------|--------|
| `POST`   | `/api/v1/alert-rules`     | สร้าง rule (validate per-type) |
| `GET`    | `/api/v1/alert-rules`     | list + filter (`enabled`, `type`, `device_id`) + pagination |
| `GET`    | `/api/v1/alert-rules/:id` | ดึง rule |
| `PUT`    | `/api/v1/alert-rules/:id` | แก้ไข (partial) |
| `DELETE` | `/api/v1/alert-rules/:id` | ลบ |

```bash
# rule: temperature > 30 = warning, cooldown 60s, เฉพาะ device นี้
curl -X POST http://localhost:3000/api/v1/alert-rules -H 'Content-Type: application/json' \
  -d '{"name":"High Temp","type":"threshold","severity":"warning",
       "device_id":"sensor-temp-001","cooldown_seconds":60,
       "condition":{"metric":"temperature","operator":"gt","value":30}}'

# ยิงค่าที่ทะลุ threshold -> alert ถูกบันทึก + ยิง webhook
curl -X POST http://localhost:3000/api/v1/sensors/data -H 'Content-Type: application/json' \
  -d '{"device_id":"sensor-temp-001","fields":{"temperature":35}}'
```

ตั้ง webhook (Slack incoming webhook) ผ่าน `APP_ALERT_WEBHOOK_URL` — URL เป็น
**config เท่านั้น ไม่รับจาก request** และถูก validate กัน SSRF ตอน startup
(ปฏิเสธ scheme ที่ไม่ใช่ http/https และ host ที่ชี้ private/loopback/link-local
รวมถึง metadata endpoint `169.254.169.254` เว้นแต่ตั้ง
`APP_ALERT_WEBHOOK_ALLOW_PRIVATE_HOSTS=true` สำหรับ dev) payload ของ webhook
ไม่มี secret ใดๆ

---

## Authentication & RBAC (JWT)

เปิดใช้งานด้วย `APP_AUTH_ENABLED=true` (ค่า default). เมื่อเปิด ทุก route ใต้
`/api/v1` (ยกเว้น `/auth/register`, `/auth/login`, `/auth/refresh`) ต้องแนบ
access token แบบ `Authorization: Bearer <token>` โดยบังคับสิทธิ์ **ที่ฝั่ง server**:

- **viewer** — อ่านได้ (GET ทุก resource)
- **operator** — เพิ่มสิทธิ์ mutation (POST/PUT/PATCH/DELETE) เช่น จัดการ device, alert rule, สั่ง command
- **admin** — เพิ่มสิทธิ์จัดการผู้ใช้ (`/api/v1/users`)

JWT secret มาจาก env เท่านั้น (`APP_AUTH_JWT_SECRET`) — **ไม่มี default และ
startup จะ fail closed** ถ้าไม่ตั้งหรือสั้นกว่า 32 bytes เพื่อไม่ให้เซ็น token
ด้วย key ที่คาดเดาได้ รหัสผ่าน hash ด้วย **argon2id** ส่วน token ใช้ HS256 และ
verifier ปฏิเสธ `alg:none` / การสับ algorithm (RS/HS confusion), token ที่หมดอายุ,
และ refresh token ที่ถูกนำมาใช้แทน access token (มี leeway สำหรับ clock skew)

```bash
# สร้าง JWT secret (อย่างน้อย 32 bytes)
openssl rand -base64 48   # ใส่ใน APP_AUTH_JWT_SECRET

# bootstrap admin คนแรก (ทำงานครั้งเดียวตอน collection ว่าง)
make seed-admin ADMIN_EMAIL=admin@you.dev ADMIN_PASSWORD='a-strong-password'
# หรือผ่าน env: APP_AUTH_SEED_ADMIN_EMAIL / _USERNAME / _PASSWORD

# login -> ได้ access + refresh token
curl -X POST http://localhost:3000/api/v1/auth/login -H 'Content-Type: application/json' \
  -d '{"email":"admin@you.dev","password":"a-strong-password"}'

# เรียก endpoint ที่ต้อง auth
curl http://localhost:3000/api/v1/auth/me -H "Authorization: Bearer <access_token>"

# ต่ออายุ access token ด้วย refresh token
curl -X POST http://localhost:3000/api/v1/auth/refresh -H 'Content-Type: application/json' \
  -d '{"refresh_token":"<refresh_token>"}'
```

มาตรการความปลอดภัยเพิ่มเติม: error ของ login เป็นข้อความ generic ตัวเดียว
(กัน user enumeration), throttle/lockout ต่อบัญชีหลัง login ผิดหลายครั้ง
(`APP_AUTH_LOGIN_MAX_ATTEMPTS`), เทียบรหัสผ่านแบบ constant-time, filter ของ
MongoDB เป็น typed (กัน NoSQL injection) และ password hash ไม่เคยถูก serialize
ออก API. Admin web console (`frontend-admin/`) เก็บ access token ไว้ใน memory
และ attach Bearer header อัตโนมัติ พร้อม silent refresh เมื่อเจอ 401

---

## พอร์ตที่ใช้ (Service Ports)

| Service | Port | หมายเหตุ |
|---------|------|----------|
| Backend API | `3000` | REST + WebSocket (`/api/v1/ws`) |
| MongoDB | `27017` | |
| Mosquitto (MQTT) | `1883` | + WebSocket ที่ `9001` |
| InfluxDB | `8086` | UI + HTTP API |

---

## เวอร์ชันของ Tech Stack (Pinned Versions)

ทุก dependency และ image ถูก pin เวอร์ชันไว้เพื่อให้ workshop ทำซ้ำได้เหมือนกันทุกเครื่อง

| ส่วนประกอบ | เวอร์ชัน |
|-----------|----------|
| Go (toolchain) | 1.26.4 (module `go 1.25`) |
| Fiber | `github.com/gofiber/fiber/v2` v2.52.13 |
| Logger | `go.uber.org/zap` v1.28.0 |
| Config | `github.com/spf13/viper` v1.21.0 |
| MongoDB server | `mongo:8.0.16` (8.0 LTS) |
| MongoDB Go driver | `go.mongodb.org/mongo-driver/v2` v2.7.0 |
| Validation | `github.com/go-playground/validator/v10` v10.30.3 |
| JWT | `github.com/golang-jwt/jwt/v5` v5.3.1 |
| Password hashing (argon2id) | `golang.org/x/crypto` v0.53.0 |
| InfluxDB Go client | `github.com/influxdata/influxdb-client-go/v2` v2.14.0 |
| MQTT Go client | `github.com/eclipse/paho.mqtt.golang` v1.5.1 |
| WebSocket (Fiber) | `github.com/gofiber/contrib/websocket` v1.3.4 |
| MQTT broker | `eclipse-mosquitto:2.0.22` |
| Time-series DB | `influxdb:2.7.12` |
| Metrics agent | `telegraf:1.39.0` |

### ทำไมเลือก InfluxDB 2.7 (ไม่ใช่ InfluxDB 3)

เราเลือก **InfluxDB 2.7** สำหรับ workshop ด้วยเหตุผลดังนี้

- **มี UI / Token / Org / Bucket ในตัว** — provisioning ผ่าน `DOCKER_INFLUXDB_INIT_*`
  ได้ในคำสั่งเดียว เหมาะกับการสอน ไม่ต้อง config แยก
- **เข้ากับเรื่องราว TICK stack** ที่ workshop วางไว้ (Telegraf → InfluxDB → alerting/dashboard)
  ได้ตรงไปตรงมา และ ecosystem นิ่งกว่า
- **InfluxDB 3 Core** เป็นการ rewrite ใหม่ทั้งหมด (Apache Arrow + DataFusion), ใช้ port 8181,
  ตัด Flux ออก, ไม่มี Chronograf/Kapacitor และยังอยู่ในช่วงปรับปรุงประสิทธิภาพ — เหมาะกับ
  edge/production บางกรณีมากกว่าการสอนพื้นฐาน

เมื่อ workshop ต้องการย้ายไป InfluxDB 3 ในอนาคต สามารถสลับ image และปรับ Telegraf output
ได้ภายหลัง

### หมายเหตุเรื่อง MongoDB กับ Linux kernel ≥ 6.19 (SERVER-121912)

MongoDB 8.0+ มี startup guard ที่จะหยุดทำงานบน Docker host ที่ใช้ Linux kernel ตั้งแต่ 6.19
ขึ้นไป (รวมถึง OrbStack / Lima / Colima VM รุ่นใหม่) เนื่องจาก bug ใน TCMalloc/rseq ABI
patch ล่าสุดของ MongoDB จะ exit ทันทีพร้อมข้อความ
`MongoDB cannot start: Linux kernel versions 6.19 and newer ...`

เราจึง pin ไว้ที่ **`mongo:8.0.16`** ซึ่งเป็น patch ใน 8.0 LTS ตัวล่าสุดที่ยัง boot ได้บน host
เหล่านี้ หาก host ของคุณใช้ kernel เก่ากว่า สามารถปรับขึ้นเป็น patch ที่ใหม่กว่าได้

---

## ⚠️ หมายเหตุด้านความปลอดภัย (Development Only)

ค่า default ทั้งหมด (รหัสผ่าน MongoDB/InfluxDB, InfluxDB token, anonymous MQTT)
ตั้งไว้เพื่อความสะดวกใน local development **เท่านั้น** ห้ามนำไปใช้ใน production —
ต้องเปลี่ยน credential, ปิด anonymous บน MQTT และเปิด authentication/TLS ก่อนเสมอ

API authentication (JWT + RBAC) เปิดเป็น default แล้ว (`APP_AUTH_ENABLED=true`)
โดย `APP_AUTH_JWT_SECRET` ต้องถูกตั้งเป็นค่าสุ่มที่ยาวพอ มิฉะนั้น backend จะไม่
ยอม start. สำหรับ production ควรตั้ง `APP_CORS_ALLOW_ORIGINS` ให้เจาะจง origin ของ
admin console (ไม่ใช้ `*`) และหมุนรหัสผ่าน admin ที่ seed ไว้หลัง login ครั้งแรก

---

## License

MIT
