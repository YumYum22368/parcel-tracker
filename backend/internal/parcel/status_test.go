package parcel

import (
	"encoding/json"
	"slices"
	"testing"
)

// ไล่ทุกคู่สถานะ (5x5) เพื่อให้แน่ใจว่าคู่ที่ไม่ได้อนุญาตไว้ถูกปฏิเสธทั้งหมด
func TestCanTransition(t *testing.T) {
	allowed := map[[2]Status]bool{
		{StatusPending, StatusPacked}:    true,
		{StatusPacked, StatusShipped}:    true,
		{StatusShipped, StatusDelivered}: true,
		{StatusPending, StatusCancelled}: true,
		{StatusPacked, StatusCancelled}:  true,
	}
	all := []Status{StatusPending, StatusPacked, StatusShipped, StatusDelivered, StatusCancelled}

	for _, from := range all {
		for _, to := range all {
			want := allowed[[2]Status{from, to}]
			if got := CanTransition(from, to); got != want {
				t.Errorf("CanTransition(%s, %s) = %v, want %v", from, to, got, want)
			}
		}
	}
}

func TestNextStatuses(t *testing.T) {
	want := []Status{StatusPacked, StatusCancelled}
	if got := NextStatuses(StatusPending); !slices.Equal(got, want) {
		t.Errorf("NextStatuses(PENDING) = %v, want %v", got, want)
	}
}

// สถานะสุดท้ายต้องตอบ [] ไม่ใช่ null เพราะ frontend เรียก .map() กับค่านี้
func TestToResponse_TerminalStatusIsEmptyArray(t *testing.T) {
	for _, s := range []Status{StatusDelivered, StatusCancelled} {
		body, err := json.Marshal(ToResponse(Parcel{Status: s}))
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(body, &fields); err != nil {
			t.Fatal(err)
		}
		if got := string(fields["allowed_next_statuses"]); got != "[]" {
			t.Errorf("%s: allowed_next_statuses = %s, want []", s, got)
		}
	}
}

func TestParseStatus(t *testing.T) {
	if got, ok := ParseStatus("PACKED"); !ok || got != StatusPacked {
		t.Errorf("ParseStatus(PACKED) = %q, %v", got, ok)
	}
	for _, in := range []string{"packed", "", "UNKNOWN"} {
		if _, ok := ParseStatus(in); ok {
			t.Errorf("ParseStatus(%q) ต้องไม่ผ่าน", in)
		}
	}
}
