# แผนพัฒนาตัวเอง: Go Engineer (KBTG) → System Analyst / Tech Lead

> เขียนเมื่อ 9 ธ.ค. 2569 · อ้างอิง 2 JD: **Software Engineer (Golang) — KBTG** และ **System Analyst (Lead) — รับช่วงระบบจาก vendor**
> สมมติเวลาว่าง **15–20 ชม./สัปดาห์** ถ้ามีเวลามากกว่านี้ ให้บีบแต่ละ phase ให้สั้นลง ไม่ต้องข้ามขั้น

---

## 0. ภาพรวม: สอง JD นี้คือเป้าคนละระยะ

| | KBTG Go Engineer | System Analyst (Lead) |
| --- | --- | --- |
| ระดับ | ไม่ระบุ (น่าจะ junior–mid ได้) | 7+ ปี, lead/architect 3+ ปี |
| ระยะเป้าหมาย | **ตอนนี้ – 6 เดือน** | **5–7 ปี** |
| หัวใจ | Go, concurrency, API, test, เอกสาร | รับช่วงระบบ, เอกสาร, security gate, change control, คุมทีม |
| สิ่งที่มีอยู่แล้ว | SQL/ledger/lock จาก Warehouse System, REST, Docker | TypeScript, NestJS, Next.js, Postgres, Mongo |

**กลยุทธ์:** ทำ **โปรเจกต์เดียว (Mini Core Banking)** ที่ใช้ได้กับทั้งสอง JD
- แกนหลักเขียนด้วย Go เพื่อตอบ KBTG
- ส่วนรอบ ๆ เช่น NestJS back-office, Next.js admin, Kong, Kafka, เอกสาร SA และ security scan ใช้ตอบ JD ฝั่ง SA
- ทักษะ SA ที่ต้องใช้คนจริง (change control, requirement) ให้ฝึกกับงานลูกค้าฟรีแลนซ์ที่ทำอยู่แล้ว

> **ของเดิมที่ใช้ได้เลย:** Warehouse & Sales Document System มี append-only ledger, reversal แทนการแก้ประวัติ, `SELECT … FOR UPDATE` และ test ยิงพร้อมกัน 50 request
> แนวคิดเดียวกับระบบธนาคารเกือบทั้งหมด ใช้เป็นเรื่องเล่าตอนสัมภาษณ์ KBTG ได้ตั้งแต่วันนี้

---

## 1. สัปดาห์นี้ (ก่อนเริ่มเรียน)

- [ ] **เช็ก JD ของ KBTG:** สถานที่ขึ้นว่า "แพร่" (อาจกรอกผิด ปกติอยู่กรุงเทพฯ) และระดับตำแหน่ง ถาม HR หรือดูประกาศซ้ำ
- [ ] **สมัคร KBTG เลย ไม่ต้องรอเก่ง Go** ระหว่างรอเรียก สัมภาษณ์ใช้เวลาหลายสัปดาห์ ให้เรียนไปตาม Phase 1
- [ ] **อัปเดต CV:** ใส่ "Currently learning Go" พร้อมลิงก์ repo ได้ แต่อย่าใส่ Go เป็น skill หลักจนกว่าจะมีงานโชว์
- [ ] **JD ของ SA ตอนนี้ยังไม่ต้องสมัคร** ถ้าจะสมัคร ให้ตอบตัวเลขจำนวนปีตามจริง
- [ ] ตั้ง repo `go_project` เป็น git และ push ขึ้น GitHub ตั้งแต่ commit แรก ให้ประวัติการทำงานเป็นหลักฐาน

---

## 2. Phase 1 — Go พื้นฐานและ Concurrency (สัปดาห์ 1–4)

**เป้า:** ตอบคำถาม Go ตอนสัมภาษณ์ได้ และเขียน concurrency pattern ได้เองโดยไม่ต้องเปิดดู

### เนื้อหา
| สัปดาห์ | หัวข้อ | แหล่งเรียน |
| --- | --- | --- |
| 1 | Syntax, type, zero value, slice/map, struct, embedding, method, interface, error (`%w`, `errors.Is/As`), defer | A Tour of Go, *Learn Go with Tests* (ฟรี) |
| 2 | Generics, package/module, `cmd/` `internal/`, `go vet`, `golangci-lint`, table-driven test, `httptest` | *Learn Go with Tests*, Effective Go |
| 3 | Goroutine, channel, `select`, `sync.*`, `context`, `errgroup`, `go test -race` | *Concurrency in Go* (Katherine Cox-Buday) |
| 4 | Runtime: GMP, escape analysis, GC, `pprof`, benchmark | Go blog, `go tool pprof` |

### งานที่ต้องส่ง (repo `go-drills/`)
- [ ] `gotchas/` — test ยืนยันคำตอบ 4 ข้อยอดฮิต: nil interface, slice ใช้ backing array ร่วม, ลำดับ defer, เขียน nil map
- [ ] `workerpool/` — worker pool ที่ยกเลิกด้วย `context` ได้, มี test ด้วย `-race`
- [ ] `ratelimit/` — rate limiter แบบ token bucket เขียนเอง แล้วเทียบกับ `x/time/rate`
- [ ] `ttlcache/` — cache ที่หลาย goroutine ใช้พร้อมกันได้ มี TTL และ benchmark (`allocs/op`)
- [ ] `fanout/` — ยิง HTTP ไป N ที่พร้อมกัน มี timeout รวม ใช้ `errgroup`
- [ ] `transfer/` — **ฟังก์ชันโอนเงินในหน่วยความจำ** ที่ไม่ race และไม่ deadlock (lock ตามลำดับ ID) พร้อม test 1,000 goroutine ที่ยอดรวมต้องไม่เปลี่ยน
- [ ] LeetCode ด้วย Go 25 ข้อ (Easy 15, Medium 10) เน้น array, hashmap, two pointers, stack, heap, LRU Cache

**ผ่าน Phase 1 เมื่อ:** อธิบายโค้ดทุกข้อข้างบนเป็นภาษาอังกฤษได้ใน 2 นาที และ `go test -race ./...` ผ่านทั้งหมด

---

## 3. Phase 2 — Mini Core Banking v1 (สัปดาห์ 5–10)

**เป้า:** มีงานโชว์ Go ระดับ production 1 ชิ้นที่ตรงกับโดเมนธนาคาร

### Scope
- เปิดบัญชี / ปิดบัญชี
- ฝาก / ถอน / โอน (ต้องส่ง `Idempotency-Key`)
- ดูยอดและ statement แบบแบ่งหน้า (cursor pagination)
- กลับรายการ (reversal) — ห้าม UPDATE/DELETE รายการเก่า

### โครงโปรเจกต์
```
go_project/
  cmd/api/main.go             # อ่าน config, ต่อ DB, start server, graceful shutdown
  internal/
    account/                  # handler, service, repository ของบัญชี
    ledger/                   # double-entry: journal + postings
    transfer/                 # use case การโอน (idempotency + lock order)
    platform/                 # db, logger (slog), middleware, config
  db/migrations/              # goose หรือ golang-migrate
  db/queries/                 # SQL สำหรับ sqlc
  deploy/                     # Dockerfile (multi-stage, distroless), docker-compose.yml
  docs/                       # ERD, sequence diagram, ADR
```

### Data model (ร่าง)
| ตาราง | คอลัมน์สำคัญ | กติกา |
| --- | --- | --- |
| `accounts` | `id`, `number`, `currency`, `status`, `version` | ห้ามลบ |
| `journal_entries` | `id`, `kind`, `idempotency_key` (unique), `reverses_id`, `created_at` (UTC) | append-only |
| `postings` | `entry_id`, `account_id`, `amount_minor` (int64, + เครดิต / − เดบิต) | ผลรวมต่อ entry = 0 เสมอ |
| `account_balances` | `account_id`, `balance_minor`, `updated_at` | cache ที่อัปเดตใน transaction เดียวกับ postings |
| `idempotency_keys` | `key`, `request_hash`, `response`, `status` | ส่ง key เดิม + body ต่าง → 422 |
| `outbox` | `id`, `topic`, `payload`, `published_at` | ใช้ใน Phase 3 |

### Requirement ทางเทคนิค
- [ ] เงินเป็น `int64` หน่วยสตางค์ ห้ามมี `float64` ใน code path ของเงิน (เพิ่ม lint rule หรือ test ตรวจ)
- [ ] โอนเงิน: `BEGIN` → `SELECT … FOR UPDATE` ทั้งสองบัญชีเรียงตาม ID → เช็กยอด → insert entry + postings → update balances → `COMMIT`
- [ ] Reconcile endpoint: `SUM(postings)` ต้องเท่ากับ `account_balances` ทุกบัญชี
- [ ] `log/slog` แบบ JSON, มี request id, ปิดบังเลขบัญชีใน log (`123-4-xxxx-0`)
- [ ] Middleware: recover, request id, logging, timeout
- [ ] `http.Server` ตั้ง timeout ครบ, graceful shutdown ด้วย `signal.NotifyContext`
- [ ] `/healthz`, `/readyz` และ Prometheus metrics (`transfer_total`, `transfer_duration_seconds`)
- [ ] OpenAPI spec (เขียนเองหรือใช้ swaggo)

### Test
- [ ] Unit test แบบ table-driven สำหรับ service (mock repository ผ่าน interface)
- [ ] Integration test ด้วย `testcontainers-go` (Postgres จริง)
- [ ] **Concurrency test:** 100 goroutine โอนไขว้กันระหว่าง 10 บัญชี → ยอดรวมทั้งระบบต้องเท่าเดิม ไม่มียอดติดลบ ไม่มี deadlock
- [ ] **Idempotency test:** ส่งคำขอเดิมซ้ำ 20 ครั้งพร้อมกัน → โอนแค่ครั้งเดียว
- [ ] Fuzz test กับตัว parse จำนวนเงิน
- [ ] CI บน GitHub Actions: `golangci-lint` → `go test -race -cover` → build image

### เอกสาร (ภาษาอังกฤษ)
- [ ] README: วิธีรัน, วิธี test, ภาพรวม design
- [ ] ERD และ sequence diagram ของการโอน (Mermaid)
- [ ] ADR อย่างน้อย 3 ฉบับ: *Money as int64 minor units*, *Pessimistic lock with ordered acquisition*, *Idempotency key storage*

**ผ่าน Phase 2 เมื่อ:** clone repo แล้ว `docker compose up` ใช้งานได้ภายใน 1 คำสั่ง และ CI เขียว

---

## 4. Phase 3 — Distributed / Microservices (สัปดาห์ 11–14)

**เป้า:** ครอบคลุม messaging, gateway, observability และ Kubernetes ซึ่งทั้งสอง JD ต้องการ

- [ ] **Outbox → Kafka:** worker อ่าน `outbox` แล้ว publish ไป Kafka, มี retry + backoff + jitter
- [ ] **notification-service (Go):** consumer ที่ idempotent (เก็บ message id ที่ทำแล้ว) + dead letter topic
- [ ] **gRPC:** ให้ notification-service หรือ fraud-check เรียกกันผ่าน gRPC + protobuf มี interceptor สำหรับ log และ deadline
- [ ] **Kong API Gateway** หน้า service ทั้งหมด: JWT plugin, rate-limiting, CORS, ตั้งค่าแบบ declarative ด้วย decK
- [ ] **OpenTelemetry:** trace เดียวต่อเนื่องจาก Kong → API → Kafka → consumer ดูใน Jaeger หรือ Tempo
- [ ] **Grafana dashboard:** RPS, p95 latency, error rate, consumer lag
- [ ] **Kubernetes (kind หรือ k3s ในเครื่อง):** Deployment, Service, Ingress, ConfigMap/Secret, liveness/readiness probe, HPA และรวมเป็น Helm chart
- [ ] ทดสอบ rolling update ขณะยิงโหลด (k6) แล้ว error ต้องเป็น 0
- [ ] **ActiveMQ (ทฤษฎี + lab เล็ก):** queue vs topic, durable subscription, redelivery policy, DLQ เพราะ JD ฝั่ง SA ระบุชื่อตรง ๆ ทำ lab 1 วันด้วย ActiveMQ Artemis ใน Docker
- [ ] ADR เพิ่ม: *Outbox over dual write*, *At-least-once + idempotent consumer*, *When NOT to split a microservice*

---

## 5. Phase 4 — ทักษะ System Analyst บนโปรเจกต์เดียวกัน (สัปดาห์ 15–18)

### 5.1 Stack ฝั่ง TypeScript (ต่อยอดของที่มี)
- [ ] **back-office API ด้วย NestJS:** อนุมัติการเปิดบัญชี, ดู audit log ใช้ guard, interceptor, pipe, exception filter, `@nestjs/microservices` (Kafka) ให้ครบ
- [ ] **admin ด้วย Next.js:** ค้นหาบัญชี, ดู statement, กดกลับรายการ (ต้องขออนุมัติ 2 คน — maker/checker)
- [ ] **Python service เล็ก ๆ 1 ตัว:** เช่น fraud score แบบ rule-based (FastAPI) เพื่อฝึกอ่านและรีวิวโค้ดหลายภาษา
- [ ] ข้อมูล audit ลง MongoDB เพื่อให้มีทั้ง SQL และ document store

### 5.2 Secure SDLC
- [ ] **SAST:** Semgrep + SonarQube (Community) ใน CI
- [ ] **SCA:** Trivy (image + dependency) และสร้าง SBOM ด้วย Syft
- [ ] **DAST:** OWASP ZAP baseline scan กับ API ที่รันอยู่
- [ ] **รายงาน triage** (`docs/security/triage.md`): ทุก finding ต้องมีคะแนน CVSS, ตรวจ reachability และผลตัดสินว่า *fix* หรือ *false positive + เหตุผล + หลักฐาน*
- [ ] ทำตาราง OWASP Top 10 → จุดในระบบ → วิธีป้องกันที่ใช้

### 5.3 เอกสารแบบ SA
- [ ] **C4 model** ระดับ Context, Container, Component
- [ ] **Use case + business rules แยกเป็นเอกสาร** (เช่น BR-07 "ถอนเกินยอดไม่ได้", BR-12 "กลับรายการต้องมี 2 คนอนุมัติ")
- [ ] **Acceptance criteria แบบ Given/When/Then** และ **Requirement Traceability Matrix:** requirement → ไฟล์/ฟังก์ชัน → test → UAT scenario
- [ ] **Data flow diagram** ที่ตอบได้ว่า "field นี้ว่างได้เมื่อไรและค่ามาจากไหน" สำหรับ 3 field ที่ security น่าจะถาม

### 5.4 ระบบที่เน็ตถูกจำกัด (ทำเป็น drill 1 สุดสัปดาห์)
- [ ] ตั้ง Harbor (image registry) + Nexus (npm/Go/PyPI proxy) ในเครื่อง
- [ ] ปิดเน็ตของ build container แล้ว build ทั้งระบบจาก source ให้ได้ เขียนขั้นตอนเป็น runbook
- [ ] Pin version ทุกตัว: lockfile, `go.sum`, image digest

---

## 6. งานคู่ขนาน (ทำตลอดทั้งแผน)

### 6.1 Reverse documentation (ฝึกหัวใจของ JD SA) — เดือนละ 1 ชิ้น
- เลือกโปรเจกต์ open source ขนาดกลางที่เอกสารน้อย (NestJS หรือ Go)
- ทำตามลำดับ: entry point → routing → ไล่ flow หลัก 2 flow → ERD จาก schema จริง (DBeaver/SchemaSpy) → C4 → sequence diagram → characterization test 5 ตัวที่ล็อกพฤติกรรมเดิม
- เผยแพร่เป็น repo หรือบทความภาษาอังกฤษ

### 6.2 Change control กับงานลูกค้าจริง (Thnp.Make.Web)
- ทุกงานลูกค้า ทำ requirement + acceptance criteria เป็นลายลักษณ์อักษร
- ทำ **CR log**: คำขอ → แยกว่าเป็น defect หรือ new requirement → ประเมินชั่วโมง → ราคา → อนุมัติ
- ทำ **RAID log** (Risks, Assumptions, Issues, Decisions) ต่อโปรเจกต์
- เก็บไว้ใช้เป็นเรื่องเล่า STAR ตอนสัมภาษณ์ว่าเคยคุม scope ใต้สัญญา fixed price

### 6.3 ภาษา
- **อังกฤษ:** README, ADR และ PR description ภาษาอังกฤษทั้งหมด อัดเสียงอธิบายโปรเจกต์ 2 นาทีทุกสัปดาห์
- **ไทยเชิงธุรกิจ:** เขียนสรุปการตัดสินใจให้ลูกค้าที่ไม่ใช่สายเทคอ่านเข้าใจ (JD SA ต้องการทั้งสองภาษา)

### 6.4 Agile
- ใช้ Jira (ฟรี) หรือ GitHub Projects วางงาน Phase 2–4 เป็น sprint ละ 2 สัปดาห์ มี story point และ retrospective สั้น ๆ

---

## 7. เตรียมสัมภาษณ์ KBTG (เริ่มทันทีที่ได้นัด)

### เรื่องเล่า STAR (ภาษาอังกฤษ) ที่ต้องมี
1. **Warehouse ledger:** ป้องกันขายเกินสต็อกด้วย row lock, test 50 concurrent, reversal แทนการแก้ประวัติ
2. **INET:** pipeline อัปโหลดรูป (Sharp/HEIC → S3) และ workflow ยืนยันแผนจัดส่งที่ใช้ transaction
3. **Mini Core Banking:** idempotency + การโอนที่ไม่ deadlock
4. **งานลูกค้าจริง:** เว็บคลินิกที่ได้ SEO 100 และการคุย scope กับลูกค้า

### คำถามเทคนิคที่ต้องตอบได้
- Goroutine กับ thread ต่างกันอย่างไร / ควรใช้ channel หรือ mutex / `context` มีไว้ทำอะไร
- ทำไม `err == nil` ถึงเป็น false ได้ / value receiver กับ pointer receiver
- กันโอนเงินซ้ำ / เก็บเงินเป็น type อะไร / โอนพร้อมกันไม่ให้ deadlock
- Service ช้า หาสาเหตุอย่างไร (metric → trace → pprof → EXPLAIN)
- Deploy โดยระบบไม่ล่ม (rolling + readiness + graceful shutdown)
- Kafka ส่งซ้ำ ทำอย่างไร (idempotent consumer)

### ซ้อม
- [ ] Mock interview กับเพื่อนหรือ Claude สัปดาห์ละ 1 ครั้ง
- [ ] เขียนโค้ดโดยพูดอธิบายไปด้วย (think aloud) เป็นภาษาอังกฤษ

---

## 8. ตารางเทียบ JD → สิ่งที่ใช้พิสูจน์

| ข้อกำหนดใน JD | หลักฐาน | Phase |
| --- | --- | --- |
| KBTG: design & develop, coding | Mini Core Banking (Go) | 2 |
| KBTG: quality ผ่าน testing | testcontainers, race test, fuzz, CI | 2 |
| KBTG: documentation, flowchart, diagram | README, ERD, sequence, ADR | 2–3 |
| KBTG: operational feasibility | ADR ที่เทียบทางเลือก 2–3 แบบ | 2–4 |
| SA: Next.js / NestJS / Go / Python | back-office, admin, core, fraud service | 2, 4 |
| SA: Kong + message queue | Kong + Kafka + ActiveMQ lab | 3 |
| SA: Postgres / Mongo / Oracle | Postgres (core), Mongo (audit), Oracle: อ่าน dialect + PL/SQL พื้นฐาน | 2, 4 |
| SA: Docker / K8s / on-prem จำกัดเน็ต | Helm chart + offline build drill | 3, 4 |
| SA: SAST / SCA / DAST | รายงาน triage | 4 |
| SA: functional/technical spec, RTM | C4, use case, BR, Given/When/Then, RTM | 4 |
| SA: reverse documentation / รับช่วง codebase | งานคู่ขนาน 6.1 | ต่อเนื่อง |
| SA: change control, scope, ลูกค้า | CR log + RAID log จากงานฟรีแลนซ์ | ต่อเนื่อง |
| SA: คุมทีม, สัมภาษณ์, mentor | **ยังทำไม่ได้ตอนนี้** — ต้องได้มาจากงานจริง | ปีที่ 3+ |

---

## 9. เส้นทางระยะยาว

| ช่วง | ตำแหน่งเป้าหมาย | สิ่งที่ต้องสะสม |
| --- | --- | --- |
| เดือน 0–6 | Go / Backend Engineer (junior–mid) เช่น KBTG, ธนาคาร, fintech | Mini Core Banking + สมัครงาน |
| ปี 1–3 | Software Engineer → Senior | ดูแลระบบจริงใน production, on-call, เริ่มรีวิวโค้ดคนอื่น, เขียน design doc |
| ปี 3–5 | Senior / Junior SA / Tech Lead ทีมเล็ก | เป็นเจ้าของ module, คุยลูกค้า, ทำ estimate, mentor น้องใหม่, ร่วมรับมอบงานจาก vendor สัก 1 ครั้ง |
| ปี 5–7 | Lead SA / Architect (ระดับ JD ฝั่ง SA) | นำทีม, คุม security gate, ทำ change control ใต้สัญญา, ประสานงานกับพาร์ตเนอร์ต่างประเทศ |

**จุดเปลี่ยนที่ช่วยให้ถึงเร็วขึ้น:** ทำงานในโปรเจกต์ที่ **รับช่วงระบบจาก vendor หรือ modernize ระบบเก่า** ให้ได้อย่างน้อย 1 ครั้ง JD ฝั่ง SA ถามหาประสบการณ์นี้ตรง ๆ และหาได้ยากที่สุด

---

## 10. Checklist รายเดือน (เอาไว้ติ๊ก)

| เดือน | ช่วงเวลา (ประมาณ) | ต้องเสร็จ |
| --- | --- | --- |
| 1 | ธ.ค. 69 – ม.ค. 70 | สมัคร KBTG, Phase 1 ครบ, LeetCode 25 ข้อ |
| 2 | ม.ค. – ก.พ. 70 | Core Banking: schema, โอนเงิน, idempotency, test พร้อมกัน |
| 3 | ก.พ. – มี.ค. 70 | Core Banking: observability, Docker, CI, เอกสาร → **สมัครงานรอบใหญ่** |
| 4 | มี.ค. – เม.ย. 70 | Kafka + outbox, gRPC, Kong, OpenTelemetry, K8s |
| 5 | เม.ย. – พ.ค. 70 | NestJS + Next.js back-office, security scan + triage |
| 6 | พ.ค. – มิ.ย. 70 | เอกสาร SA ครบชุด, offline build drill, reverse-doc ชิ้นที่ 2 |
