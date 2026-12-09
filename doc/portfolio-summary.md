# สรุป Portfolio — Thanapon Jianjoho

> ที่มา: `D:\thanapon\portfolio_thanapon` (สรุปจาก `README.md`, `CLAUDE.md` และ `src/data/*`) — 9 ธ.ค. 2569

Repo นี้มี 2 ส่วนในเว็บเดียว:

| ส่วน | Route | กลุ่มเป้าหมาย | ภาษา / ธีม |
| --- | --- | --- | --- |
| **Thnp.Make.Web** — เว็บขายงานฟรีแลนซ์ | `/`, `/services`, `/work`, `/pricing`, `/contact` | คลินิกและร้านค้าในโคราช | ไทย, ธีมสว่าง (teal `#0f5f73`, amber `#b45309`, Noto Sans Thai) |
| **CV / Portfolio** สำหรับสมัครงาน | `/cv` (noindex, ไม่ลิงก์จากหน้าขาย) | HR / บริษัท | อังกฤษ, ธีม Dark Cyber + WebGL hero |

---

## 1. โปรไฟล์

- **ชื่อ:** Thanapon Jianjoho (ธนพล)
- **ตำแหน่ง:** Backend Developer — Node.js & TypeScript, API Architect, DevOps
- **Tagline:** I build scalable, maintainable backend systems.
- **ที่อยู่:** นครราชสีมา
- **ติดต่อ:** 063-032-6643 · GitHub [thanaponnnn1](https://github.com/thanaponnnn1)
  - อีเมลใน CV: thanapon.ji@kkumail.com
  - อีเมลธุรกิจ: wwe12xx@gmail.com
  - LINE OA: `@961kmaol` (https://lin.ee/onxRZ4t) — LINE ส่วนตัว `thanapon5678` เลิกใช้แล้ว
- **ตัวเลขบน CV:** 13 โปรเจกต์ · 2 บริษัท · 4 ฐานข้อมูล · 3 ปีที่เขียนโค้ด

### การศึกษา

| สถาบัน | หลักสูตร | GPA | ช่วงเวลา |
| --- | --- | --- | --- |
| มหาวิทยาลัยขอนแก่น | วิศวกรรมคอมพิวเตอร์ (Digital Media) | 2.67 | 2021–2025 |
| โรงเรียนราชสีมาวิทยาลัย | วิทย์-คณิต | 3.49 | 2014–2020 |

---

## 2. ประสบการณ์ทำงาน

### INET (Internet Thailand PCL) — Software Engineer (Backend), Full-time · ม.ค.–พ.ค. 2026
Backend ของระบบลงทะเบียนคนขับและจัดการขนส่ง (fleet logistics) ระดับองค์กร
- REST API ด้วย Node.js (Express) + MySQL: CRUD, ลงทะเบียนรถ, dropdown เส้นทางฟาร์ม/ซัพพลายเออร์
- Workflow ยืนยัน/ปฏิเสธแผนจัดส่ง เปลี่ยนสถานะหลายตารางแบบ transaction ผ่าน connection pool
- Query ประวัติเชิงวิเคราะห์: index, aggregate, subquery, server-side pagination
- อัปโหลดหลายไฟล์ + แปลงรูปด้วย Sharp / HEIC-convert แล้วส่งขึ้น AWS S3

### National Telecom (NT) — Research Assistant (ฝึกงาน) · 22 เม.ย.–7 มิ.ย. 2024
งานวิจัย "AI ตรวจจับและวิเคราะห์ลายมือจากภาพถ่าย" ที่ Innovation Center
- Pipeline Computer Vision ด้วย Python + OpenCV, จัดเตรียม dataset จาก Roboflow/GitHub
- ปรับภาพฝ่ามือให้ตรงด้วย MediaPipe landmarks, เทรนโมเดลด้วย PyTorch บน Colab
- จำแนกเส้นด้วย K-means และวัดความยาวเส้นโดยอิง landmark

---

## 3. ทักษะ

| กลุ่ม | เทคโนโลยี |
| --- | --- |
| Backend | Node.js, Express, NestJS, TypeScript, Rust (Axum), REST API |
| Database | MySQL, PostgreSQL, MongoDB, Redis |
| ORM | Prisma, Drizzle |
| Auth | JWT, Clerk |
| Cloud & DevOps | AWS S3/EC2, Docker, Docker Compose, GitHub Actions, CI/CD, Linux |
| Frontend | React, Next.js, Angular, Tailwind CSS |
| Mobile | React Native, Expo, Expo Router, Reanimated |
| Testing & Docs | Jest, ts-jest, Swagger, Postman |
| อื่น ๆ | Git, Python, OpenCV, PyTorch |

---

## 4. โปรเจกต์ (13 ชิ้นบน `/cv`)

### Backend & Full-Stack
| โปรเจกต์ | ปี | จุดเด่น | Stack |
| --- | --- | --- | --- |
| **Warehouse & Sales Document System** ⭐ | 2026 | Stock ledger แบบ append-only, FIFO/FEFO costing, row lock กัน oversell (ทดสอบ 50 concurrent), state machine ใบเสนอราคา→ใบแจ้งหนี้, สแกนบาร์โค้ด, integration test 360 เคส | NestJS, Prisma, PostgreSQL, Next.js, Argon2, Zod, Docker |
| **Employee Management System** ⭐ | 2026 | Rust API + refresh token rotation พร้อมตรวจจับการขโมย token, RBAC, กันลบแอดมินคนสุดท้าย, docker compose ครบชุด | Rust, Axum, SQLx, PostgreSQL, Angular Material |
| **E-Commerce Store & Admin** ⭐ | 2026 | ตะกร้า คูปอง Stripe checkout, Redis cache, Cloudinary | React, Express, MongoDB, Redis, Stripe |
| **UploadNest** ⭐ | 2026 | File storage บน S3, API key แบบ scoped, streaming ไฟล์ใหญ่, graceful shutdown | Node.js, Express, MongoDB, S3, Redis |
| **Productify** ⭐ | 2026 | PERN stack, Drizzle relation + cascade delete, Clerk social login | PostgreSQL, Express, React, Drizzle, Clerk |
| Authentication System | 2026 | JWT ใน httpOnly cookie, ยืนยันอีเมล, reset password, CSRF | MERN, bcrypt, Mailtrap |
| Finanseer | 2026 | Finance dashboard + ML prediction, unit test + coverage | MERN, Redux Toolkit, Recharts, Jest |

### Mobile
| โปรเจกต์ | ปี | จุดเด่น | Stack |
| --- | --- | --- | --- |
| **Coffee Ordering & Rewards App** ⭐ | 2026 | สะสมดาว/แลกรางวัล, วาดรูปแก้วด้วย Skia, UI ภาษาไทยเป็นหลัก | Expo, React Native, Reanimated, TanStack Query, Zustand |

### DevOps
| โปรเจกต์ | ปี | จุดเด่น | Stack |
| --- | --- | --- | --- |
| **Docker + CI/CD + GitHub Actions** ⭐ | 2026 | MERN หลาย container, pipeline lint→build→deploy ขึ้น EC2 ผ่าน SSH | Docker, GitHub Actions, AWS EC2 |

### AI / Computer Vision
| โปรเจกต์ | ปี | จุดเด่น | Stack |
| --- | --- | --- | --- |
| **Flood Risk Assessment** ⭐ | 2026 | วิเคราะห์ความเสี่ยงน้ำท่วมจากพิกัด/รูป ด้วย Gemini AI + fallback parsing | Next.js, FastAPI, Gemini |
| Football Analysis | 2025 | YOLOv5 track ผู้เล่น, แยกทีมด้วย K-means, วัดความเร็วด้วย homography | Python, YOLOv5, OpenCV |
| ANPR (อ่านป้ายทะเบียน) | 2025 | YOLOv8 + EasyOCR + SORT tracking, export CSV | Python, YOLOv8, EasyOCR |
| Industrial Object Counting | 2025 | นับถุงปูนบนสายพานด้วย tripwire แยกทิศ IN/OUT | Python, YOLOv8, CVZone |

⭐ = featured บนหน้า `/cv`

---

## 5. ใบรับรองและกิจกรรม

- **Machine Learning A-Z** — Udemy (25 เม.ย. 2025, 43 ชม.)
- **ก้าวแรกสู่ Fullstack Data** — Peerapon (25 พ.ค. 2025)
- **Research Assistant Certification** — NT Innovation Center (2024)
- **Peer Tutor แคลคูลัสวิศวกรรม 1** — สโมสรนักศึกษาวิศวฯ มข. (จำนวนเชิงซ้อน, อนุพันธ์)

---

## 6. ธุรกิจ Thnp.Make.Web (เว็บขายงาน)

**จุดยืน:** ฟรีแลนซ์ทำเว็บในโคราช ขายเว็บและระบบนัดหมายให้คลินิกและร้านค้า ทุกหน้ามีเป้าหมายเดียวคือให้ลูกค้ากดปุ่ม LINE
เวลาทำการ 9:00–18:00 · ตอบภายใน 2 ชั่วโมง · รับงานพร้อมกันไม่เกิน 2 โปรเจกต์ · ไม่รับยิงแอด

### บริการและราคาเริ่มต้น

| บริการ | ราคาเริ่มต้น (บาท) |
| --- | ---: |
| เว็บไซต์ (คลินิก / ธุรกิจ) | 10,000 |
| บอท LINE รับออเดอร์ | 15,000 |
| ร้านค้าออนไลน์ | 20,000 |
| แอปมือถือ iOS + Android | 20,000 |
| ระบบจัดการธุรกิจ + Dashboard | 30,000 |
| ระบบนัดหมายคลินิก | 30,000 |

- **ระบบคลินิกแบบรายเดือน:** ค่าติดตั้ง 20,000 + 3,500/เดือน
- **ค่าดูแลรายเดือน:** Basic 1,500 · Standard 3,500 · Pro 8,900
- **เงื่อนไข:** ไม่รวม VAT/โดเมน/โฮสต์ · มัดจำ 40% · แก้ฟรี 2 รอบต่อขั้นตอน · รับประกัน 90 วัน

### ผลงาน (Case studies บน `/work`)

| เคส | ประเภท | ลูกค้า | ผลลัพธ์ |
| --- | --- | --- | --- |
| เว็บคลินิกทันตกรรม | ลูกค้าจริง | Beyond B (โคราช) | Lighthouse SEO 100, Accessibility 100, Desktop 95–99; เว็บเปิดไม่กี่วันขึ้นหน้า 3 Google คำว่า "จัดฟันใสโคราช ราคา" (24 ก.ย. 2569); ลดหน้าแรกจาก 1,061 KB เหลือ 597 KB |
| ระบบนัดหมายคลินิก | **เดโม** (ยังไม่มีคลินิกใช้จริง) | THNP Clinic (แบรนด์สมมติ) | เตือนนัด LINE ก่อน 1 วัน/2 ชม., ส่งคิวว่างให้คนรอ, ตามลูกค้าที่หายไป 3 เดือน+, สรุปยอดส่ง LINE ทุกคืน, สิทธิ์ 3 ระดับ |
| เว็บเต็นท์รถมือสอง | ลูกค้า* | วี ออโต้คาร์ส (โคราช) | ค้นหาภาษาไทย ("ดีแมค" เจอ D-Max), คำนวณค่างวด, ฟอร์มขายรถเข้า LINE, หลังบ้าน 11 หน้า |
| ร้านค้าออนไลน์ | ลูกค้า* | ลิ้นเทพ (อาหารพร้อมทาน) | จ่าย QR พร้อมเพย์ผ่าน Omise (นับถอยหลัง 15 นาที), คืนสต็อกอัตโนมัติเมื่อไม่จ่าย, หลังบ้านดูยอดหน้าเดียว, export CSV |

\* ในโค้ดยังมีหมายเหตุ `CONFIRM via I-9` — สถานะ "ลูกค้าจริง" ยังรอยืนยัน

---

## 7. เทคนิคของตัวเว็บ portfolio

- **Stack:** Next.js 16 (App Router), React 19, TypeScript, Tailwind CSS v4
- **`/cv`:** three.js / React Three Fiber (shader เนบิวลา อนุภาค กริดนีออน), GSAP ScrollTrigger, Lenis, Motion; ลดคุณภาพอัตโนมัติตาม fps และข้าม WebGL เมื่อผู้ใช้ตั้ง reduced-motion
- **ฟอร์มติดต่อ (`/api/contact`):** ส่ง lead เข้า LINE เจ้าของ + อีเมลผ่าน Resend (สำเร็จถ้าช่องทางใดช่องทางหนึ่งส่งถึง)
- **Analytics:** Umami เก็บแค่ 2 event (`line-click`, `contact-submit`)
- **Test:** Vitest (unit) + Playwright (e2e บน viewport Pixel 7 และ iPhone SE)
- **Deploy:** Vercel หรือ Docker (`node:24-alpine`, standalone, non-root); CI บน GitHub Actions รัน lint → typecheck → test → build → e2e → docker build
- **เนื้อหาทั้งหมด** อยู่ใน `src/data/` แก้ที่เดียวแล้วเปลี่ยนทั้งเว็บ; ตัวเลขทุกตัวต้องมีแหล่งที่มา

---

## 8. เรื่องที่ยังค้าง

- ยังไม่ได้ใส่ชื่อภาษาไทย (`nameTh` ยังเป็นภาษาอังกฤษ)
- ยังไม่มี testimonial (บล็อก Trust ซ่อนอยู่)
- LINE Messaging API ยังไม่เปิด — การส่ง lead เข้า LINE ยังไม่ทำงานจนกว่าจะใส่ token
- เคสบอท LINE (auto_messenger) และแอปกาแฟ ยังไม่ได้ลงในหน้าขาย
- ยังไม่มีวิดีโอเดโมระบบคลินิก (I-14)
- ยืนยันสถานะลูกค้าจริงของเคสเต็นท์รถและร้านค้าออนไลน์ (I-9)
- รายการค้างทั้งหมดอยู่ที่ `docs/superpowers/plans/2026-09-25-inputs.md`
