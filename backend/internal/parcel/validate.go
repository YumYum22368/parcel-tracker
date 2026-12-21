package parcel

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	maxTextLength   = 200
	defaultPageSize = 10
	maxPageSize     = 100
	maxPage         = 1_000_000 // กันเลขหน้าใหญ่จนคำนวณ OFFSET แล้วล้น
	maxSearchLength = 100
)

// ValidationError คือ error ที่เกิดจากผู้ใช้ส่งข้อมูลผิด handler จะตอบ 400
// type ไหนมี method Error() string ถือเป็น error ได้เลย ไม่ต้องประกาศ implements
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

// CreateParcelInput คือข้อมูลที่ผู้ใช้ส่งมาตอนสร้างพัสดุ
// ไม่มี status เพราะพัสดุใหม่เริ่มที่ PENDING เสมอ
type CreateParcelInput struct {
	SenderName   string `json:"sender_name"`
	ReceiverName string `json:"receiver_name"`
	Destination  string `json:"destination"`
}

// ValidateCreate ตัดช่องว่างหัวท้าย ตรวจทุกช่อง แล้วคืนค่าที่พร้อมบันทึก
func ValidateCreate(in CreateParcelInput) (CreateParcelInput, error) {
	var err error
	if in.SenderName, err = cleanText("sender_name", in.SenderName); err != nil {
		return CreateParcelInput{}, err
	}
	if in.ReceiverName, err = cleanText("receiver_name", in.ReceiverName); err != nil {
		return CreateParcelInput{}, err
	}
	if in.Destination, err = cleanText("destination", in.Destination); err != nil {
		return CreateParcelInput{}, err
	}
	return in, nil
}

func cleanText(field, value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", &ValidationError{Message: fmt.Sprintf("กรุณากรอก %s", field)}
	}
	// len() ใน Go นับ byte จึงต้องใช้ RuneCountInString นับตัวอักษร
	if utf8.RuneCountInString(value) > maxTextLength {
		return "", &ValidationError{Message: fmt.Sprintf("%s ต้องยาวไม่เกิน %d ตัวอักษร", field, maxTextLength)}
	}
	return value, nil
}

// ParsePagination แปลง page และ page_size จาก query string ค่าว่างใช้ค่าเริ่มต้น
func ParsePagination(pageStr, sizeStr string) (page, size int, err error) {
	if page, err = parseIntInRange("page", pageStr, 1, maxPage); err != nil {
		return 0, 0, err
	}
	if size, err = parseIntInRange("page_size", sizeStr, defaultPageSize, maxPageSize); err != nil {
		return 0, 0, err
	}
	return page, size, nil
}

func parseIntInRange(field, value string, fallback, max int) (int, error) {
	if value == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 1 || n > max {
		return 0, &ValidationError{Message: fmt.Sprintf("%s ต้องเป็นตัวเลข 1 ถึง %d", field, max)}
	}
	return n, nil
}
