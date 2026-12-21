// Package parcel รวมทุกอย่างเกี่ยวกับพัสดุ: ข้อมูล กฎสถานะ และ API
package parcel

import "time"

// Status เป็น string ที่ตั้งชื่อ type ใหม่ คล้าย union type ใน TypeScript
// แต่ Go ไม่ได้ห้ามค่าแปลกให้ ค่าที่มาจากภายนอกจึงต้องผ่าน ParseStatus ก่อน
type Status string

const (
	StatusPending   Status = "PENDING"
	StatusPacked    Status = "PACKED"
	StatusShipped   Status = "SHIPPED"
	StatusDelivered Status = "DELIVERED"
	StatusCancelled Status = "CANCELLED"
)

// Parcel คือพัสดุหนึ่งชิ้นตามที่เก็บใน DB
// ข้อความใน `json:"..."` กำหนดชื่อ field ตอนแปลงเป็น JSON
type Parcel struct {
	ID             int64  `json:"id"`
	TrackingNumber string `json:"tracking_number"`
	SenderName     string `json:"sender_name"`
	ReceiverName   string `json:"receiver_name"`
	Destination    string `json:"destination"`
	Status         Status `json:"status"`
	// pointer เพราะพัสดุที่ไม่ได้ยกเลิกไม่มีเหตุผล nil จะเป็น null ใน JSON และ NULL ใน DB
	CancelReason *string   `json:"cancel_reason"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// ParcelResponse คือสิ่งที่ API ตอบ: ทุก field ของ Parcel บวกสถานะที่เปลี่ยนต่อได้
// การใส่ Parcel โดยไม่ตั้งชื่อ field ทำให้ JSON ออกมาชั้นเดียว เหมือน { ...parcel } ใน TypeScript
type ParcelResponse struct {
	Parcel
	AllowedNextStatuses []Status `json:"allowed_next_statuses"`
}

func ToResponse(p Parcel) ParcelResponse {
	return ParcelResponse{Parcel: p, AllowedNextStatuses: NextStatuses(p.Status)}
}
