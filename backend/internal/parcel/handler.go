package parcel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/labstack/echo/v4"
)

// error ที่ repository ส่งกลับมา writeError เป็นคนแปลงเป็น HTTP status
var (
	ErrNotFound          = errors.New("ไม่พบพัสดุ")
	ErrStatusConflict    = errors.New("สถานะของพัสดุนี้เปลี่ยนไปแล้ว กรุณาโหลดใหม่")
	ErrDuplicateTracking = errors.New("เลข tracking ซ้ำ กรุณาลองใหม่")
)

// Repository คือสิ่งที่ handler ต้องการจากฐานข้อมูล
// เป็น interface เพื่อให้เทสใส่ตัวจำลองแทน Postgres ได้
type Repository interface {
	Create(ctx context.Context, in CreateParcelInput, now time.Time) (Parcel, error)
	// List กรองตาม status ถ้าเป็น nil แปลว่าเอาทุกสถานะ
	// query ค้นใน tracking ผู้ส่ง ผู้รับ และที่อยู่ ค่าว่างแปลว่าไม่ค้น คืนรายการของหน้านั้นและจำนวนทั้งหมด
	List(ctx context.Context, status *Status, query string, page, size int) ([]Parcel, int, error)
	// Get คืน ErrNotFound ถ้าไม่มี id นี้
	Get(ctx context.Context, id int64) (Parcel, error)
	// UpdateStatus เปลี่ยนเฉพาะเมื่อสถานะใน DB ยังเป็น from ไม่งั้นคืน ErrStatusConflict
	// reason เก็บเฉพาะตอนยกเลิก สถานะอื่นส่ง nil
	UpdateStatus(ctx context.Context, id int64, from, to Status, reason *string) (Parcel, error)
}

// Cache คือสิ่งที่ handler ต้องการจาก Redis ค่า bool ของ Get บอกว่าเจอหรือไม่
type Cache interface {
	Get(ctx context.Context, id int64) (Parcel, bool, error)
	Set(ctx context.Context, p Parcel) error
	Delete(ctx context.Context, id int64) error
}

type Handler struct {
	repo  Repository
	cache Cache
	now   func() time.Time
}

func NewHandler(repo Repository, cache Cache, now func() time.Time) *Handler {
	return &Handler{repo: repo, cache: cache, now: now}
}

// Register ผูก URL กับฟังก์ชัน
func (h *Handler) Register(e *echo.Echo) {
	e.POST("/parcels", h.create)
	e.GET("/parcels", h.list)
	e.GET("/parcels/:id", h.get)
	e.PATCH("/parcels/:id/status", h.updateStatus)
}

type ListResponse struct {
	Items    []ParcelResponse `json:"items"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
	Total    int              `json:"total"`
}

func (h *Handler) create(c echo.Context) error {
	var in CreateParcelInput
	if err := readJSON(c, &in); err != nil {
		return writeError(c, err)
	}
	in, err := ValidateCreate(in)
	if err != nil {
		return writeError(c, err)
	}
	p, err := h.repo.Create(c.Request().Context(), in, h.now())
	if err != nil {
		return writeError(c, err)
	}
	return c.JSON(http.StatusCreated, ToResponse(p))
}

func (h *Handler) list(c echo.Context) error {
	page, size, err := ParsePagination(c.QueryParam("page"), c.QueryParam("page_size"))
	if err != nil {
		return writeError(c, err)
	}

	var filter *Status // nil = ไม่กรอง
	if s := c.QueryParam("status"); s != "" {
		status, err := requireStatus(s)
		if err != nil {
			return writeError(c, err)
		}
		filter = &status
	}

	query := strings.TrimSpace(c.QueryParam("q"))
	if utf8.RuneCountInString(query) > maxSearchLength {
		return writeError(c, &ValidationError{Message: fmt.Sprintf("q ต้องยาวไม่เกิน %d ตัวอักษร", maxSearchLength)})
	}

	parcels, total, err := h.repo.List(c.Request().Context(), filter, query, page, size)
	if err != nil {
		return writeError(c, err)
	}

	// make ให้ slice ว่างที่ไม่ใช่ nil หน้าที่ไม่มีข้อมูลจึงตอบ [] แทน null
	items := make([]ParcelResponse, 0, len(parcels))
	for _, p := range parcels {
		items = append(items, ToResponse(p))
	}
	return c.JSON(http.StatusOK, ListResponse{Items: items, Page: page, PageSize: size, Total: total})
}

// get อ่านจาก cache ก่อน ไม่เจอค่อยอ่าน DB แล้วเก็บลง cache
// cache มีปัญหาแค่ log ไว้ เพราะ DB ยังตอบได้
func (h *Handler) get(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return writeError(c, err)
	}
	ctx := c.Request().Context()

	p, found, err := h.cache.Get(ctx, id)
	if err != nil {
		log.Printf("อ่าน cache ของพัสดุ %d ไม่ได้: %v", id, err)
	}
	if found {
		c.Response().Header().Set("X-Cache", "HIT")
		return c.JSON(http.StatusOK, ToResponse(p))
	}

	p, err = h.repo.Get(ctx, id)
	if err != nil {
		return writeError(c, err)
	}
	if err := h.cache.Set(ctx, p); err != nil {
		log.Printf("เขียน cache ของพัสดุ %d ไม่ได้: %v", id, err)
	}
	c.Response().Header().Set("X-Cache", "MISS")
	return c.JSON(http.StatusOK, ToResponse(p))
}

func (h *Handler) updateStatus(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return writeError(c, err)
	}
	var body struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	}
	if err := readJSON(c, &body); err != nil {
		return writeError(c, err)
	}
	next, err := requireStatus(body.Status)
	if err != nil {
		return writeError(c, err)
	}
	var reason *string // nil = ไม่เก็บเหตุผล
	if next == StatusCancelled {
		text, err := cleanText("reason", body.Reason)
		if err != nil {
			return writeError(c, err)
		}
		reason = &text
	}
	ctx := c.Request().Context()

	// อ่านจาก DB เสมอ เพราะ cache อาจเป็นค่าเก่า
	current, err := h.repo.Get(ctx, id)
	if err != nil {
		return writeError(c, err)
	}
	if !CanTransition(current.Status, next) {
		msg := fmt.Sprintf("เปลี่ยนสถานะจาก %s เป็น %s ไม่ได้", current.Status, next)
		return c.JSON(http.StatusConflict, errorBody(msg))
	}

	// ส่งสถานะเดิมไปด้วย ถ้ามีคนเปลี่ยนตัดหน้า DB จะไม่อัปเดตและได้ ErrStatusConflict
	updated, err := h.repo.UpdateStatus(ctx, id, current.Status, next, reason)
	if err != nil {
		return writeError(c, err)
	}

	// ลบหลัง DB บันทึกแล้ว ใช้ WithoutCancel เพราะถ้าผู้ใช้ปิดหน้าไปก่อน ก็ยังต้องลบให้เสร็จ
	if err := h.cache.Delete(context.WithoutCancel(ctx), id); err != nil {
		log.Printf("ลบ cache ของพัสดุ %d ไม่ได้: %v", id, err)
	}
	return c.JSON(http.StatusOK, ToResponse(updated))
}

func parseID(c echo.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, &ValidationError{Message: "id ต้องเป็นตัวเลขตั้งแต่ 1 ขึ้นไป"}
	}
	return id, nil
}

func requireStatus(s string) (Status, error) {
	status, ok := ParseStatus(s)
	if !ok {
		return "", &ValidationError{Message: "status ต้องเป็น PENDING, PACKED, SHIPPED, DELIVERED หรือ CANCELLED"}
	}
	return status, nil
}

// readJSON อ่าน body ลงตัวแปรที่ dst ชี้อยู่ ผู้เรียกจึงต้องส่ง pointer (&in)
func readJSON(c echo.Context, dst any) error {
	if err := json.NewDecoder(c.Request().Body).Decode(dst); err != nil {
		return &ValidationError{Message: "รูปแบบ JSON ไม่ถูกต้อง"}
	}
	return nil
}

func errorBody(msg string) map[string]string {
	return map[string]string{"error": msg}
}

// writeError แปลง error เป็น HTTP response ที่เดียว ทุก endpoint จึงตอบรูปแบบเดียวกัน
func writeError(c echo.Context, err error) error {
	var invalid *ValidationError
	switch {
	case errors.As(err, &invalid):
		return c.JSON(http.StatusBadRequest, errorBody(invalid.Message))
	case errors.Is(err, ErrNotFound):
		return c.JSON(http.StatusNotFound, errorBody(err.Error()))
	case errors.Is(err, ErrStatusConflict), errors.Is(err, ErrDuplicateTracking):
		return c.JSON(http.StatusConflict, errorBody(err.Error()))
	case errors.Is(err, ErrTrackingExhausted):
		return c.JSON(http.StatusServiceUnavailable, errorBody(err.Error()))
	default:
		// log รายละเอียดไว้ดูเอง แต่ไม่ส่งให้ผู้ใช้ เพราะอาจมีข้อมูลภายในระบบ
		log.Printf("%s %s: %v", c.Request().Method, c.Request().URL.Path, err)
		return c.JSON(http.StatusInternalServerError, errorBody("เกิดข้อผิดพลาดในระบบ กรุณาลองใหม่"))
	}
}
