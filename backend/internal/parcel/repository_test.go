package parcel

import "testing"

// ผู้ใช้พิมพ์ % หรือ _ ต้องค้นตัวอักษรนั้นจริง ไม่ใช่ wildcard ของ LIKE
func TestEscapeLike(t *testing.T) {
	if got, want := escapeLike(`50%_a\`), `50\%\_a\\`; got != want {
		t.Errorf("escapeLike = %q, want %q", got, want)
	}
}
