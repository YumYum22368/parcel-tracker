package parcel

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateCreate_TrimsSpaces(t *testing.T) {
	got, err := ValidateCreate(CreateParcelInput{
		SenderName: "  วิชัย ", ReceiverName: "สมชาย\n", Destination: " เชียงใหม่",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := CreateParcelInput{SenderName: "วิชัย", ReceiverName: "สมชาย", Destination: "เชียงใหม่"}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestValidateCreate_Rejects(t *testing.T) {
	valid := CreateParcelInput{SenderName: "ก", ReceiverName: "ข", Destination: "ค"}
	tests := []struct {
		name  string
		edit  func(*CreateParcelInput)
		field string
	}{
		{"ผู้ส่งว่าง", func(in *CreateParcelInput) { in.SenderName = "" }, "sender_name"},
		{"ผู้รับเป็นช่องว่างล้วน", func(in *CreateParcelInput) { in.ReceiverName = "   " }, "receiver_name"},
		{"ปลายทางยาว 201 ตัว", func(in *CreateParcelInput) { in.Destination = strings.Repeat("ก", 201) }, "destination"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := valid
			tt.edit(&in)
			_, err := ValidateCreate(in)
			var ve *ValidationError
			if !errors.As(err, &ve) {
				t.Fatalf("err = %v, want *ValidationError", err)
			}
			if !strings.Contains(ve.Message, tt.field) {
				t.Errorf("ข้อความ %q ต้องบอกชื่อช่อง %s", ve.Message, tt.field)
			}
		})
	}
}

// ตัวอักษรไทย 1 ตัวใช้ 3 byte ถ้านับเป็น byte ชื่อไทยยาว 200 ตัวจะไม่ผ่าน
func TestValidateCreate_CountsCharactersNotBytes(t *testing.T) {
	in := CreateParcelInput{SenderName: "ก", ReceiverName: "ข", Destination: strings.Repeat("ก", 200)}
	if _, err := ValidateCreate(in); err != nil {
		t.Errorf("200 ตัวอักษรต้องผ่าน แต่ได้ %v", err)
	}
}

func TestParsePagination(t *testing.T) {
	tests := []struct {
		page, size         string
		wantPage, wantSize int
		wantErr            bool
	}{
		{"", "", 1, 10, false},
		{"2", "20", 2, 20, false},
		{"1", "100", 1, 100, false},
		{"0", "10", 0, 0, true},
		{"-1", "10", 0, 0, true},
		{"a", "10", 0, 0, true},
		{"1", "0", 0, 0, true},
		{"1", "101", 0, 0, true},
		// เลขใหญ่มากทำให้ OFFSET = (page-1)*size ล้น int64 แล้วติดลบ ต้องตอบ 400 ไม่ใช่ 500
		{"9223372036854775807", "100", 0, 0, true},
	}
	for _, tt := range tests {
		page, size, err := ParsePagination(tt.page, tt.size)
		if tt.wantErr {
			var ve *ValidationError
			if !errors.As(err, &ve) {
				t.Errorf("(%q, %q): err = %v, want *ValidationError", tt.page, tt.size, err)
			}
			continue
		}
		if err != nil || page != tt.wantPage || size != tt.wantSize {
			t.Errorf("(%q, %q) = %d, %d, %v", tt.page, tt.size, page, size, err)
		}
	}
}
