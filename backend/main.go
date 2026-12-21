package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/redis/go-redis/v9"

	"parcel-tracker/internal/parcel"
)

func main() {
	ctx := context.Background()

	// pool เก็บ connection ไว้ใช้ซ้ำ ไม่ต้องต่อ Postgres ใหม่ทุก request
	pool, err := pgxpool.New(ctx, env("DATABASE_URL", "postgres://parcel:parcel@localhost:5432/parcel?sslmode=disable"))
	if err != nil {
		log.Fatalf("DATABASE_URL ไม่ถูกต้อง: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("ต่อ Postgres ไม่ได้: %v", err)
	}

	ttlSeconds, err := strconv.Atoi(env("CACHE_TTL_SECONDS", "300"))
	if err != nil || ttlSeconds < 1 {
		log.Fatal("CACHE_TTL_SECONDS ต้องเป็นจำนวนวินาทีตั้งแต่ 1 ขึ้นไป")
	}

	// ไม่ ping Redis ตอนเริ่ม เพราะระบบทำงานต่อได้แม้ไม่มี cache
	// timeout สั้นและไม่ลองซ้ำ ถ้า Redis ล่มจะได้ไปอ่าน DB ทันที
	redisClient := redis.NewClient(&redis.Options{
		Addr:          env("REDIS_ADDR", "localhost:6379"),
		DialTimeout:   500 * time.Millisecond,
		ReadTimeout:   500 * time.Millisecond,
		WriteTimeout:  500 * time.Millisecond,
		MaxRetries:    -1,
		DialerRetries: 1,
	})
	defer redisClient.Close()

	e := echo.New()
	e.HTTPErrorHandler = jsonErrorHandler
	e.Use(middleware.RequestLogger(), middleware.Recover(), middleware.BodyLimit("1M"))

	handler := parcel.NewHandler(
		parcel.NewPgRepository(pool),
		parcel.NewRedisCache(redisClient, time.Duration(ttlSeconds)*time.Second),
		time.Now,
	)
	handler.Register(e)
	registerSwagger(e)

	e.Logger.Fatal(e.Start(":" + env("PORT", "8080")))
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// jsonErrorHandler ให้ error ของ Echo เอง เช่น URL ไม่มีอยู่ ตอบ { "error": ... } เหมือน API ตัวอื่น
func jsonErrorHandler(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}
	code, msg := http.StatusInternalServerError, "เกิดข้อผิดพลาดในระบบ กรุณาลองใหม่"
	var httpErr *echo.HTTPError
	if errors.As(err, &httpErr) {
		code = httpErr.Code
		msg = http.StatusText(code)
	}
	if err := c.JSON(code, map[string]string{"error": msg}); err != nil {
		log.Printf("ส่ง error response ไม่ได้: %v", err)
	}
}
