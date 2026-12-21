-- Postgres รันไฟล์นี้เองครั้งเดียวตอนสร้าง volume ครั้งแรก
-- ถ้าแก้ไฟล์นี้ ต้องล้าง volume ด้วย docker compose down -v

CREATE TABLE parcels (
    id              BIGSERIAL PRIMARY KEY,
    tracking_number TEXT NOT NULL UNIQUE,
    sender_name     TEXT NOT NULL,
    receiver_name   TEXT NOT NULL,
    destination     TEXT NOT NULL,
    status          TEXT NOT NULL DEFAULT 'PENDING'
        CHECK (status IN ('PENDING', 'PACKED', 'SHIPPED', 'DELIVERED', 'CANCELLED')),
    cancel_reason   TEXT, -- มีค่าเฉพาะพัสดุที่ยกเลิก
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- หน้ารายการเรียงใหม่สุดก่อน ทั้งแบบกรองสถานะและไม่กรอง
CREATE INDEX parcels_status_created_idx ON parcels (status, created_at DESC, id DESC);
CREATE INDEX parcels_created_idx ON parcels (created_at DESC, id DESC);

-- ลำดับล่าสุดของแต่ละวัน ใช้ออกเลข tracking
CREATE TABLE tracking_counters (
    day        DATE PRIMARY KEY,
    last_value BIGINT NOT NULL
);
