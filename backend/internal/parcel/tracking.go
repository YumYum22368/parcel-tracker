package parcel

import (
	"errors"
	"fmt"
	"time"
	_ "time/tzdata" // ฝังข้อมูล timezone ในโปรแกรม เพราะ image ใน Docker อาจไม่มีให้
)

const (
	numbersPerLetter = 999_999 // 000001-999999 ต่อตัวอักษรหนึ่งตัว

	// MaxDailySequence คือจำนวนพัสดุสูงสุดต่อวัน (A000001 ถึง Z999999)
	MaxDailySequence int64 = 26 * numbersPerLetter
)

var ErrTrackingExhausted = errors.New("เลข tracking ของวันนี้เต็มแล้ว")

var bangkok = mustLoadLocation("Asia/Bangkok")

// mustLoadLocation หยุดโปรแกรมตั้งแต่เริ่มถ้าโหลด timezone ไม่ได้ ดีกว่าออกเลขผิดวัน
func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// DayKey คืนวันที่ไทย เช่น "2026-12-18" ใช้แยกตัวนับของแต่ละวัน
// Go กำหนดรูปแบบวันที่ด้วยวันตัวอย่าง 2006-01-02 แทน YYYY-MM-DD
func DayKey(now time.Time) string {
	return now.In(bangkok).Format("2006-01-02")
}

// FormatTracking แปลงลำดับของวัน (เริ่มที่ 1) เป็นเลข tracking เช่น TH20261218A000001
func FormatTracking(now time.Time, seq int64) (string, error) {
	if seq < 1 || seq > MaxDailySequence {
		return "", ErrTrackingExhausted
	}
	// ลบ 1 ก่อนหาร เพราะลำดับเริ่มที่ 1 แต่การหารแบ่งกลุ่มเริ่มที่ 0
	letter := 'A' + rune((seq-1)/numbersPerLetter)
	number := (seq-1)%numbersPerLetter + 1
	return fmt.Sprintf("TH%s%c%06d", now.In(bangkok).Format("20060102"), letter, number), nil
}
