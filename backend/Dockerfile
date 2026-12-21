# ขั้นที่ 1: compile เป็นไฟล์โปรแกรมเดียว
FROM golang:1.27-alpine AS build
WORKDIR /src
# copy go.mod ก่อน ถ้า dependency ไม่เปลี่ยน Docker จะใช้ของที่โหลดไว้แล้ว
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /api .

# ขั้นที่ 2: image จริงมีแค่ตัวโปรแกรม ไม่มี compiler
FROM alpine:3
COPY --from=build /api /api
USER nobody
EXPOSE 8080
CMD ["/api"]
