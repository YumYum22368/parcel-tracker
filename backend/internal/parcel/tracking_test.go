package parcel

import (
	"errors"
	"testing"
	"time"
)

func TestFormatTracking(t *testing.T) {
	now := time.Date(2026, 12, 18, 3, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		seq  int64
		want string
	}{
		{"ชิ้นแรกของวัน", 1, "TH20261218A000001"},
		{"เต็มตัวอักษร A", 999_999, "TH20261218A999999"},
		{"ขึ้นตัวอักษร B", 1_000_000, "TH20261218B000001"},
		{"เลขสุดท้ายของวัน", 25_999_974, "TH20261218Z999999"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := FormatTracking(now, tt.seq)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}

func TestFormatTracking_Exhausted(t *testing.T) {
	_, err := FormatTracking(time.Now(), MaxDailySequence+1)
	if !errors.Is(err, ErrTrackingExhausted) {
		t.Errorf("err = %v, want ErrTrackingExhausted", err)
	}
}

// 23:30 UTC ของวันที่ 17 คือ 06:30 ของวันที่ 18 ตามเวลาไทย
func TestTracking_UsesBangkokDate(t *testing.T) {
	now := time.Date(2026, 12, 17, 23, 30, 0, 0, time.UTC)

	if got := DayKey(now); got != "2026-12-18" {
		t.Errorf("DayKey = %s, want 2026-12-18", got)
	}
	got, err := FormatTracking(now, 1)
	if err != nil {
		t.Fatal(err)
	}
	if want := "TH20261218A000001"; got != want {
		t.Errorf("FormatTracking = %s, want %s", got, want)
	}
}
