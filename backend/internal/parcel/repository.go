package parcel

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const parcelColumns = `id, tracking_number, sender_name, receiver_name, destination, status, cancel_reason, created_at, updated_at`

const uniqueViolation = "23505" // รหัสของ Postgres เมื่อค่าซ้ำใน unique constraint

// PgRepository เก็บพัสดุใน Postgres มี method ครบตาม interface Repository
type PgRepository struct {
	pool *pgxpool.Pool
}

func NewPgRepository(pool *pgxpool.Pool) *PgRepository {
	return &PgRepository{pool: pool}
}

// Create ออกเลขและบันทึกพัสดุใน transaction เดียว ถ้าบันทึกไม่สำเร็จ ตัวนับจะย้อนกลับด้วย
func (r *PgRepository) Create(ctx context.Context, in CreateParcelInput, now time.Time) (Parcel, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Parcel{}, err
	}
	// defer รันตอนออกจากฟังก์ชัน คล้าย finally ถ้า Commit ไปแล้ว Rollback จะไม่มีผล
	defer tx.Rollback(ctx)

	// คำสั่งเดียวทั้งบวกและอ่านค่า Postgres ล็อกแถวของวันนั้นไว้จนจบ transaction
	// คำขอที่มาพร้อมกันจึงต้องรอคิว และได้เลขไม่ซ้ำ
	var seq int64
	err = tx.QueryRow(ctx, `
		INSERT INTO tracking_counters (day, last_value) VALUES ($1::text::date, 1)
		ON CONFLICT (day) DO UPDATE SET last_value = tracking_counters.last_value + 1
		RETURNING last_value`, DayKey(now)).Scan(&seq)
	if err != nil {
		return Parcel{}, err
	}

	tracking, err := FormatTracking(now, seq)
	if err != nil {
		return Parcel{}, err
	}

	p, err := scanParcel(tx.QueryRow(ctx, `
		INSERT INTO parcels (tracking_number, sender_name, receiver_name, destination, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING `+parcelColumns,
		tracking, in.SenderName, in.ReceiverName, in.Destination, StatusPending))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return Parcel{}, ErrDuplicateTracking
		}
		return Parcel{}, err
	}
	return p, tx.Commit(ctx)
}

func (r *PgRepository) List(ctx context.Context, status *Status, query string, page, size int) ([]Parcel, int, error) {
	// status เป็น nil จะกลายเป็น NULL เงื่อนไขจึงเป็นจริงทุกแถว เท่ากับไม่กรอง
	// query ว่างได้ pattern "%%" ซึ่งตรงทุกแถว เท่ากับไม่ค้น
	// shortcut: ILIKE '%...%' ใช้ index ไม่ได้ ต้องอ่านทุกแถว ถ้าข้อมูลถึงหลักแสนให้ใช้ pg_trgm index
	const where = ` FROM parcels WHERE ($1::text IS NULL OR status = $1)
		AND (tracking_number ILIKE $2 OR sender_name ILIKE $2 OR receiver_name ILIKE $2 OR destination ILIKE $2)`
	pattern := "%" + escapeLike(query) + "%"

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*)`+where, status, pattern).Scan(&total); err != nil {
		return nil, 0, err
	}

	// เรียง id ต่อท้ายด้วย เผื่อ created_at เท่ากัน ลำดับจะได้ไม่สลับระหว่างหน้า
	rows, err := r.pool.Query(ctx, `SELECT `+parcelColumns+where+`
		ORDER BY created_at DESC, id DESC LIMIT $3 OFFSET $4`,
		status, pattern, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	parcels, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Parcel, error) {
		return scanParcel(row)
	})
	return parcels, total, err
}

func (r *PgRepository) Get(ctx context.Context, id int64) (Parcel, error) {
	p, err := scanParcel(r.pool.QueryRow(ctx, `SELECT `+parcelColumns+` FROM parcels WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Parcel{}, ErrNotFound
	}
	return p, err
}

// UpdateStatus ใส่สถานะเดิมใน WHERE ถ้ามีคนเปลี่ยนไปก่อน จะไม่มีแถวไหนตรง
// สองคำขอที่มาพร้อมกันจึงสำเร็จได้แค่คำขอเดียว
func (r *PgRepository) UpdateStatus(ctx context.Context, id int64, from, to Status, reason *string) (Parcel, error) {
	p, err := scanParcel(r.pool.QueryRow(ctx, `
		UPDATE parcels SET status = $1, cancel_reason = $4, updated_at = now()
		WHERE id = $2 AND status = $3
		RETURNING `+parcelColumns, to, id, from, reason))
	if errors.Is(err, pgx.ErrNoRows) {
		return Parcel{}, ErrStatusConflict
	}
	return p, err
}

// scanParcel อ่านหนึ่งแถวลง struct ลำดับต้องตรงกับ parcelColumns
func scanParcel(row pgx.Row) (Parcel, error) {
	var p Parcel
	err := row.Scan(&p.ID, &p.TrackingNumber, &p.SenderName, &p.ReceiverName,
		&p.Destination, &p.Status, &p.CancelReason, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

// escapeLike ใส่ \ หน้าอักขระพิเศษของ LIKE (\ ของ Postgres คือตัว escape ค่าเริ่มต้น)
// ผู้ใช้พิมพ์ % หรือ _ จะได้ค้นตัวอักษรนั้นจริง ไม่กลายเป็น wildcard
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
