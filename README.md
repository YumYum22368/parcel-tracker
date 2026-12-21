# Mini Parcel & Status Tracker

ระบบบันทึกพัสดุและติดตามสถานะ สร้างพัสดุ ดูรายการแบบแบ่งหน้า ค้นหาด้วย Tracking ชื่อ หรือที่อยู่ กรองตามสถานะ และเปลี่ยนสถานะตามลำดับที่กำหนด

![หน้ารายการและเมนูของแต่ละแถว](docs/screenshots/menu.png)

![หน้ารายละเอียดพัสดุ](docs/screenshots/detail.png)

| ส่วน | ใช้ |
|---|---|
| Frontend | React, TypeScript, Vite, antd |
| Backend | Go, Echo v4, pgx (เขียน SQL เอง ไม่ใช้ ORM) |
| ฐานข้อมูล / cache | PostgreSQL 16, Redis 7 |

## วิธีรัน

ต้องมี Docker ที่ใช้ `docker compose` ได้ แล้วรันคำสั่งเดียวที่ root ของ repo

```bash
docker compose up --build
```

| เปิดที่ | คือ |
|---|---|
| http://localhost:3000 | หน้าเว็บ |
| http://localhost:8080/swagger | Swagger UI (หน้านี้โหลด script จาก CDN ต้องต่ออินเทอร์เน็ต) |

ไม่ต้องสร้าง `.env` เพราะทุกค่ามี default ถ้า port ชนหรืออยากเปลี่ยนค่า ให้ copy `.env.example` เป็น `.env` แล้วแก้

หยุดระบบด้วย `docker compose down` ข้อมูลยังอยู่ ถ้าต้องการล้างฐานข้อมูลด้วยให้ใช้ `docker compose down -v`

### รัน frontend แบบ dev

ต้องมี Node 24 และให้ backend รันอยู่ที่ port 8080

```bash
cd frontend
npm ci
npm run dev
```

## วิธีรันเทส

เทสไม่ต้องใช้ Postgres หรือ Redis จริง

```bash
cd backend
go test ./...
```

ถ้าเครื่องไม่มี Go ให้รันผ่าน Docker จาก root ของ repo (ใช้ได้ทั้ง bash และ PowerShell)

```bash
docker run --rm -v "${PWD}/backend:/app" -w /app golang:1.27-alpine go test ./...
```

เทสตรวจกฎสถานะครบทั้ง 25 คู่ การออกเลข tracking การตรวจ input และ handler รวมกรณี Redis ล่มกับกรณีมีคนเปลี่ยนสถานะไปก่อน

## กฎสถานะ

| จาก | ไปได้ |
|---|---|
| `PENDING` | `PACKED`, `CANCELLED` |
| `PACKED` | `SHIPPED`, `CANCELLED` |
| `SHIPPED` | `DELIVERED` |
| `DELIVERED` | สถานะสุดท้าย |
| `CANCELLED` | สถานะสุดท้าย |

คำขอที่ผิดกฎได้ `409` พร้อมข้อความ เช่น `เปลี่ยนสถานะจาก PENDING เป็น SHIPPED ไม่ได้`

การยกเลิกต้องส่งเหตุผลมาด้วย เช่น `{ "status": "CANCELLED", "reason": "ลูกค้าขอยกเลิก" }` ถ้าไม่มีเหตุผลจะได้ `400` หน้าเว็บถามยืนยันทุกครั้งที่เปลี่ยนสถานะ และถ้ายกเลิกจะให้กรอกเหตุผลในกล่องยืนยัน

## API

| Method | Path | ทำอะไร |
|---|---|---|
| `POST` | `/parcels` | สร้างพัสดุ |
| `GET` | `/parcels?page=1&page_size=10&status=PENDING&q=สมชาย` | ดึงรายการ `q` ค้นใน Tracking ผู้ส่ง ผู้รับ และที่อยู่ |
| `GET` | `/parcels/:id` | ดูรายละเอียด (ผ่าน cache) |
| `PATCH` | `/parcels/:id/status` | เปลี่ยนสถานะ |

หน้าเว็บเรียกผ่าน `/api/...` แล้ว nginx ตัด `/api` ออกก่อนส่งให้ backend ทั้งสองส่วนจึงอยู่ใน origin เดียวกันและไม่ต้องตั้ง CORS

## การตัดสินใจหลัก

**เลข tracking** ระบบออกให้ในรูปแบบ `TH` + ปีเดือนวัน + ตัวอักษร 1 ตัว + เลข 6 หลัก เช่น `TH20261218A000001` นับใหม่ทุกวันตามเวลาไทย เมื่อถึง `A999999` จะต่อด้วย `B000001` รองรับ 25,999,974 ชิ้นต่อวัน ลำดับมาจาก upsert คำสั่งเดียวใน transaction เดียวกับการสร้างพัสดุ คำขอที่เข้ามาพร้อมกันจึงไม่ได้เลขซ้ำ

**cache เฉพาะหน้ารายละเอียด** `GET /parcels/:id` อ่าน Redis ก่อน ไม่เจอจึงอ่าน Postgres แล้วเก็บไว้ 300 วินาที พอเปลี่ยนสถานะสำเร็จ backend ลบ key นั้นทิ้ง ดูผลได้จาก header `X-Cache: HIT` หรือ `MISS` หน้ารายการไม่ cache เพราะพัสดุชิ้นเดียวเปลี่ยนก็กระทบหลายหน้าและหลายตัวกรอง

**Redis ล่มแล้วระบบยังใช้ได้** backend เขียน log แล้วอ่านจาก Postgres แทน Redis ตั้งให้ไม่เก็บข้อมูลลงดิสก์ เพื่อไม่ให้ค่าเก่ากลับมาหลัง restart

**กันสองคนเปลี่ยนสถานะพร้อมกัน** `UPDATE` มีเงื่อนไข `WHERE id = ... AND status = <สถานะที่อ่านมา>` คนที่ช้ากว่าจะได้ `409` และหน้าเว็บโหลดข้อมูลใหม่ให้

**กฎสถานะอยู่ที่ backend ที่เดียว** response มี `allowed_next_statuses` ให้หน้าเว็บใช้สร้างเมนู และ backend ตรวจกฎซ้ำทุกครั้งที่มีคำขอเปลี่ยนสถานะ

**ข้อความ error เป็นภาษาไทย** หน้าเว็บแสดงข้อความจาก API ให้ผู้ใช้อ่านได้โดยไม่ต้องแปลอีกชั้น

## ข้อจำกัดและสิ่งที่จะทำต่อ

- หน้ารายละเอียดอาจแสดงสถานะเก่าได้นานสุด 5 นาที ใน 2 กรณี: มีคนเปิดดูจังหวะเดียวกับที่อีกคนเปลี่ยนสถานะ หรือ backend ต่อ Redis ไม่ได้ตอนลบ cache ข้อมูลใน Postgres ยังถูกต้อง เพราะการเปลี่ยนสถานะอ่านจาก Postgres ทุกครั้ง แก้ได้ด้วยการเทียบ `updated_at` ก่อนเขียน cache
- ไม่มี login ใครเข้าถึง API ได้ก็แก้ข้อมูลได้
- เลข tracking เรียงกันจึงเดาได้ ถ้าเปิดให้คนทั่วไปค้นหาด้วยเลขนี้ ต้องตรวจสิทธิ์หรือเพิ่มส่วนสุ่ม
- ไม่มี migration `db/schema.sql` รันเฉพาะตอนสร้างฐานข้อมูลครั้งแรก ถ้าแก้ไฟล์นี้ต้องรัน `docker compose down -v` ซึ่งลบข้อมูลเดิมทั้งหมด
- ไม่เก็บประวัติว่าใครเปลี่ยนสถานะเมื่อไหร่
- ยังไม่มีเทสฝั่ง frontend และเทส SQL กับฐานข้อมูลจริง

## วิธีเพิ่มสถานะใหม่

1. `backend/internal/parcel/model.go` เพิ่มค่าคงที่
2. `backend/internal/parcel/status.go` เพิ่มใน map `transitions`
3. `backend/internal/parcel/handler.go` เพิ่มชื่อในข้อความ error ของ `status`
4. `db/schema.sql` เพิ่มใน `CHECK` แล้วล้างฐานข้อมูลตามหัวข้อข้อจำกัด
5. `frontend/src/api.ts` เพิ่มใน `PARCEL_STATUSES`
6. `frontend/src/components/StatusTag.tsx` เพิ่มสี ถ้าลืม TypeScript จะ build ไม่ผ่าน
7. `backend/openapi.yaml` และ `backend/internal/parcel/status_test.go` แก้ให้ตรงกัน
