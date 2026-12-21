# ขั้นที่ 1: build React เป็นไฟล์ static
FROM node:24-alpine AS build
WORKDIR /src
# copy package.json ก่อน ถ้า dependency ไม่เปลี่ยน Docker จะใช้ของที่ลงไว้แล้ว
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

# ขั้นที่ 2: image จริงมีแค่ nginx กับไฟล์ที่ build แล้ว
FROM nginx:1.27-alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/dist /usr/share/nginx/html
