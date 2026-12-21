package parcel

import "slices"

// transitions คือกฎเปลี่ยนสถานะทั้งหมด: จากสถานะนี้ไปสถานะไหนได้บ้าง
// สถานะสุดท้ายใช้ slice ว่าง ไม่ใช่ nil เพราะ nil จะกลายเป็น null ใน JSON
var transitions = map[Status][]Status{
	StatusPending:   {StatusPacked, StatusCancelled},
	StatusPacked:    {StatusShipped, StatusCancelled},
	StatusShipped:   {StatusDelivered},
	StatusDelivered: {},
	StatusCancelled: {},
}

// NextStatuses คืนสถานะที่เปลี่ยนต่อได้จาก from
func NextStatuses(from Status) []Status {
	return transitions[from]
}

// CanTransition บอกว่าเปลี่ยนจาก from ไป to ได้หรือไม่
func CanTransition(from, to Status) bool {
	return slices.Contains(transitions[from], to)
}

// ParseStatus ตรวจข้อความจากภายนอกว่าเป็นสถานะที่รู้จัก
// Go คืนได้หลายค่า ตัวที่สอง (ok) บอกว่าผ่านหรือไม่ แทนการ throw
func ParseStatus(s string) (Status, bool) {
	status := Status(s)
	_, ok := transitions[status]
	return status, ok
}
