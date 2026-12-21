package parcel

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
)

// fakeRepo แทน Postgres ตอนเทส เก็บข้อมูลใน map
type fakeRepo struct {
	parcels   map[int64]Parcel
	getCalls  int
	createErr error
	updateErr error
	listQuery string // คำค้นที่ handler ส่งมาครั้งล่าสุด
}

func (r *fakeRepo) Create(_ context.Context, in CreateParcelInput, now time.Time) (Parcel, error) {
	if r.createErr != nil {
		return Parcel{}, r.createErr
	}
	p := Parcel{
		ID: int64(len(r.parcels) + 1), TrackingNumber: "TH20261218A000001",
		SenderName: in.SenderName, ReceiverName: in.ReceiverName, Destination: in.Destination,
		Status: StatusPending, CreatedAt: now, UpdatedAt: now,
	}
	r.parcels[p.ID] = p
	return p, nil
}

func (r *fakeRepo) List(_ context.Context, _ *Status, query string, page, _ int) ([]Parcel, int, error) {
	r.listQuery = query
	if page > 1 {
		return nil, len(r.parcels), nil
	}
	items := []Parcel{}
	for _, p := range r.parcels {
		items = append(items, p)
	}
	return items, len(r.parcels), nil
}

func (r *fakeRepo) Get(_ context.Context, id int64) (Parcel, error) {
	r.getCalls++
	p, ok := r.parcels[id]
	if !ok {
		return Parcel{}, ErrNotFound
	}
	return p, nil
}

func (r *fakeRepo) UpdateStatus(_ context.Context, id int64, _, to Status, reason *string) (Parcel, error) {
	if r.updateErr != nil {
		return Parcel{}, r.updateErr
	}
	p := r.parcels[id]
	p.Status = to
	p.CancelReason = reason
	r.parcels[id] = p
	return p, nil
}

// fakeCache แทน Redis ตั้ง err เพื่อจำลองว่า Redis ล่ม
type fakeCache struct {
	items map[int64]Parcel
	err   error
}

func (c *fakeCache) Get(_ context.Context, id int64) (Parcel, bool, error) {
	if c.err != nil {
		return Parcel{}, false, c.err
	}
	p, ok := c.items[id]
	return p, ok, nil
}

func (c *fakeCache) Set(_ context.Context, p Parcel) error {
	if c.err != nil {
		return c.err
	}
	c.items[p.ID] = p
	return nil
}

func (c *fakeCache) Delete(_ context.Context, id int64) error {
	if c.err != nil {
		return c.err
	}
	delete(c.items, id)
	return nil
}

// newTestAPI สร้าง API ที่มีพัสดุ id 1, 2, ... ตามสถานะที่ส่งมา
func newTestAPI(statuses ...Status) (*echo.Echo, *fakeRepo, *fakeCache) {
	repo := &fakeRepo{parcels: map[int64]Parcel{}}
	for i, s := range statuses {
		id := int64(i + 1)
		repo.parcels[id] = Parcel{ID: id, Status: s}
	}
	cache := &fakeCache{items: map[int64]Parcel{}}
	e := echo.New()
	NewHandler(repo, cache, time.Now).Register(e)
	return e, repo, cache
}

func send(e *echo.Echo, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("body ไม่ใช่ JSON: %s", rec.Body)
	}
	return v
}

// wantError ตรวจ status code และรูปแบบ { "error": "..." } แล้วคืนข้อความ
func wantError(t *testing.T, rec *httptest.ResponseRecorder, code int) string {
	t.Helper()
	if rec.Code != code {
		t.Fatalf("status = %d, want %d, body %s", rec.Code, code, rec.Body)
	}
	msg := decode[map[string]string](t, rec)["error"]
	if msg == "" {
		t.Fatalf("ต้องมี key error: %s", rec.Body)
	}
	return msg
}

func wantOK(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body %s", rec.Code, rec.Body)
	}
}

const validBody = `{"sender_name":"วิชัย","receiver_name":"สมชาย","destination":"เชียงใหม่"}`

func TestCreate_AlwaysStartsPending(t *testing.T) {
	e, _, _ := newTestAPI()
	body := `{"sender_name":" วิชัย ","receiver_name":"สมชาย","destination":"เชียงใหม่","status":"SHIPPED"}`
	rec := send(e, http.MethodPost, "/parcels", body)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201, body %s", rec.Code, rec.Body)
	}
	got := decode[ParcelResponse](t, rec)
	if got.Status != StatusPending || got.SenderName != "วิชัย" {
		t.Errorf("got %+v", got)
	}
	if want := []Status{StatusPacked, StatusCancelled}; !slices.Equal(got.AllowedNextStatuses, want) {
		t.Errorf("allowed_next_statuses = %v, want %v", got.AllowedNextStatuses, want)
	}
}

func TestCreate_BadInput(t *testing.T) {
	e, repo, _ := newTestAPI()
	for _, body := range []string{
		`{"sender_name":"  ","receiver_name":"ข","destination":"ค"}`,
		`{`,
		``,
	} {
		wantError(t, send(e, http.MethodPost, "/parcels", body), http.StatusBadRequest)
	}
	if len(repo.parcels) != 0 {
		t.Error("input ผิดต้องไม่ถูกบันทึก")
	}
}

func TestCreate_RepositoryErrors(t *testing.T) {
	tests := []struct {
		err  error
		code int
	}{
		{ErrTrackingExhausted, http.StatusServiceUnavailable},
		{ErrDuplicateTracking, http.StatusConflict},
		{errors.New("password=secret"), http.StatusInternalServerError},
	}
	for _, tt := range tests {
		e, repo, _ := newTestAPI()
		repo.createErr = tt.err
		msg := wantError(t, send(e, http.MethodPost, "/parcels", validBody), tt.code)
		if strings.Contains(msg, "secret") {
			t.Error("รายละเอียด error ภายในต้องไม่หลุดไปถึงผู้ใช้")
		}
	}
}

func TestList_PageBeyondEndIsEmptyArray(t *testing.T) {
	e, _, _ := newTestAPI(StatusPending, StatusPending, StatusPending)
	rec := send(e, http.MethodGet, "/parcels?page=5", "")
	wantOK(t, rec)

	got := decode[map[string]json.RawMessage](t, rec)
	if string(got["items"]) != "[]" || string(got["total"]) != "3" ||
		string(got["page"]) != "5" || string(got["page_size"]) != "10" {
		t.Errorf("body = %s", rec.Body)
	}
}

func TestList_BadQuery(t *testing.T) {
	e, _, _ := newTestAPI()
	for _, q := range []string{"status=FOO", "page=0", "page_size=101", "q=" + strings.Repeat("ก", 101)} {
		wantError(t, send(e, http.MethodGet, "/parcels?"+q, ""), http.StatusBadRequest)
	}
}

func TestGet_NotFoundAndBadID(t *testing.T) {
	e, _, _ := newTestAPI()
	wantError(t, send(e, http.MethodGet, "/parcels/99", ""), http.StatusNotFound)
	wantError(t, send(e, http.MethodGet, "/parcels/abc", ""), http.StatusBadRequest)
}

func TestGet_SecondCallUsesCache(t *testing.T) {
	e, repo, _ := newTestAPI(StatusPending)
	for _, want := range []string{"MISS", "HIT"} {
		rec := send(e, http.MethodGet, "/parcels/1", "")
		wantOK(t, rec)
		if got := rec.Header().Get("X-Cache"); got != want {
			t.Errorf("X-Cache = %s, want %s", got, want)
		}
	}
	if repo.getCalls != 1 {
		t.Errorf("อ่าน DB %d ครั้ง, want 1", repo.getCalls)
	}
}

func TestGet_WorksWhenCacheIsDown(t *testing.T) {
	e, _, cache := newTestAPI(StatusPending)
	cache.err = errors.New("redis down")
	wantOK(t, send(e, http.MethodGet, "/parcels/1", ""))
}

func TestPatch_RejectsInvalidTransition(t *testing.T) {
	e, repo, _ := newTestAPI(StatusPending, StatusDelivered)

	msg := wantError(t, send(e, http.MethodPatch, "/parcels/1/status", `{"status":"SHIPPED"}`), http.StatusConflict)
	if !strings.Contains(msg, "PENDING") || !strings.Contains(msg, "SHIPPED") {
		t.Errorf("ข้อความต้องบอกทั้งสองสถานะ: %s", msg)
	}
	wantError(t, send(e, http.MethodPatch, "/parcels/2/status", `{"status":"CANCELLED","reason":"ลูกค้าขอยกเลิก"}`), http.StatusConflict)

	if repo.parcels[1].Status != StatusPending || repo.parcels[2].Status != StatusDelivered {
		t.Error("สถานะต้องไม่เปลี่ยนเมื่อคำขอผิดกฎ")
	}
}

// มีคนอื่นเปลี่ยนสถานะไปก่อน ระหว่างที่เราอ่านกับที่เราอัปเดต
func TestPatch_ConcurrentChange(t *testing.T) {
	e, repo, _ := newTestAPI(StatusPending)
	repo.updateErr = ErrStatusConflict
	wantError(t, send(e, http.MethodPatch, "/parcels/1/status", `{"status":"PACKED"}`), http.StatusConflict)
}

func TestPatch_BadRequestAndNotFound(t *testing.T) {
	e, _, _ := newTestAPI(StatusPending)
	for _, body := range []string{`{"status":"packed"}`, `{}`, `{`} {
		wantError(t, send(e, http.MethodPatch, "/parcels/1/status", body), http.StatusBadRequest)
	}
	wantError(t, send(e, http.MethodPatch, "/parcels/99/status", `{"status":"PACKED"}`), http.StatusNotFound)
}

func TestPatch_SuccessClearsCache(t *testing.T) {
	e, _, cache := newTestAPI(StatusPending)
	cache.items[1] = Parcel{ID: 1, Status: StatusPending}

	rec := send(e, http.MethodPatch, "/parcels/1/status", `{"status":"PACKED"}`)
	wantOK(t, rec)
	if got := decode[ParcelResponse](t, rec).Status; got != StatusPacked {
		t.Errorf("status = %s, want PACKED", got)
	}
	if _, ok := cache.items[1]; ok {
		t.Error("ต้องลบ cache หลังเปลี่ยนสถานะ")
	}
}

// cache ค้างค่าเก่าว่า PENDING แต่ DB เป็น SHIPPED แล้ว ต้องตัดสินจาก DB
func TestPatch_IgnoresStaleCache(t *testing.T) {
	e, _, cache := newTestAPI(StatusShipped)
	cache.items[1] = Parcel{ID: 1, Status: StatusPending}
	wantError(t, send(e, http.MethodPatch, "/parcels/1/status", `{"status":"CANCELLED","reason":"ลูกค้าขอยกเลิก"}`), http.StatusConflict)
}

func TestPatch_WorksWhenCacheIsDown(t *testing.T) {
	e, _, cache := newTestAPI(StatusPending)
	cache.err = errors.New("redis down")
	wantOK(t, send(e, http.MethodPatch, "/parcels/1/status", `{"status":"PACKED"}`))
}

func TestPatch_CancelRequiresReason(t *testing.T) {
	e, repo, _ := newTestAPI(StatusPending)
	for _, body := range []string{`{"status":"CANCELLED"}`, `{"status":"CANCELLED","reason":"   "}`} {
		wantError(t, send(e, http.MethodPatch, "/parcels/1/status", body), http.StatusBadRequest)
	}
	long := `{"status":"CANCELLED","reason":"` + strings.Repeat("ก", 201) + `"}`
	wantError(t, send(e, http.MethodPatch, "/parcels/1/status", long), http.StatusBadRequest)
	if repo.parcels[1].Status != StatusPending {
		t.Error("ไม่มีเหตุผล ต้องไม่ยกเลิก")
	}
}

func TestPatch_CancelStoresTrimmedReason(t *testing.T) {
	e, _, _ := newTestAPI(StatusPacked)
	rec := send(e, http.MethodPatch, "/parcels/1/status", `{"status":"CANCELLED","reason":"  ลูกค้าขอยกเลิก  "}`)
	wantOK(t, rec)
	got := decode[ParcelResponse](t, rec)
	if got.Status != StatusCancelled || got.CancelReason == nil || *got.CancelReason != "ลูกค้าขอยกเลิก" {
		t.Errorf("ได้ status %s เหตุผล %v", got.Status, got.CancelReason)
	}
}

// เหตุผลมีความหมายเฉพาะตอนยกเลิก สถานะอื่นส่งมาก็ไม่เก็บ
func TestPatch_ReasonIgnoredForOtherStatuses(t *testing.T) {
	e, _, _ := newTestAPI(StatusPending)
	rec := send(e, http.MethodPatch, "/parcels/1/status", `{"status":"PACKED","reason":"x"}`)
	wantOK(t, rec)
	if got := decode[ParcelResponse](t, rec).CancelReason; got != nil {
		t.Errorf("เหตุผลต้องเป็น null, ได้ %q", *got)
	}
}

func TestList_PassesTrimmedSearch(t *testing.T) {
	e, repo, _ := newTestAPI(StatusPending)
	wantOK(t, send(e, http.MethodGet, "/parcels?q=%20A000001%20", ""))
	if repo.listQuery != "A000001" {
		t.Errorf("q = %q, want A000001", repo.listQuery)
	}
}
