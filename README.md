# Backend Konversi Mata Uang

Backend Go (Gin) untuk konversi mata uang. Stack: **PostgreSQL (GORM)**, **Redis (cache-aside)**, **S3/MinIO (upload file)**, **Swagger**, **CI/CD GitHub Actions**, image ke **GHCR**, dan deploy **raw Docker Compose** ke **Dokploy**.

Repo: https://github.com/Weihp-3/backend-konversi-mata-uang

## Struktur direktori

```
cmd/server/main.go          Entry point + konfigurasi Swagger umum
internal/config             Environment variable
internal/database           Koneksi PostgreSQL + pool
internal/cache              Koneksi Redis + get/set JSON
internal/provider           Klien kurs Frankfurter
internal/model              Entity GORM + DTO request/response
internal/repository         Query riwayat konversi
internal/service            Logika konversi, cache-aside, pagination
internal/handler            HTTP handler + rute + Swagger annotation
internal/response           Envelope JSON
internal/storage            Klien S3/MinIO + upload
docs/                       Swagger generated (docs.go, swagger.json, swagger.yaml)
deployments/                docker-compose.yml (lokal) + dokploy.compose.yml (raw)
.github/workflows/          ci.yml dan cd.yml
postman/                    Collection Postman
```

## API

Base URL lokal: `http://localhost:8080`

| Method | Endpoint | Keterangan |
|---|---|---|
| GET | `/health` | Status PostgreSQL dan Redis |
| POST | `/api/v1/convert` | Konversi `{from,to,amount}`, menyimpan riwayat |
| GET | `/api/v1/rates?base=USD` | Daftar kurs terbaru (cache Redis) |
| GET | `/api/v1/history?limit=20&offset=0` | Riwayat konversi dari PostgreSQL |
| POST | `/api/v1/upload` | Upload `.csv`/`.json`/`.txt` ke S3/MinIO (multipart `file`) |
| GET | `/swagger/index.html` | Swagger UI |

Contoh body konversi:

```json
{ "from": "USD", "to": "IDR", "amount": 100 }
```

Contoh response:

```json
{
  "success": true,
  "data": {
    "id": 1,
    "from": "USD",
    "to": "IDR",
    "amount": 100,
    "rate": 16250.5,
    "result": 1625050,
    "date": "2026-12-02",
    "cached": false
  }
}
```

Kurs diambil dari [Frankfurter](https://api.frankfurter.app), disimpan di Redis dengan key `rates:latest:<BASE>` dan TTL `CACHE_TTL_MINUTES`. Permintaan kedua akan memakai cache (`cached: true`).

## Menjalankan lokal

```bash
cp .env.example .env
docker compose -f deployments/docker-compose.yml up -d --build
```

Lalu buka `http://localhost:8080/swagger/index.html`.

Tanpa Docker: jalankan PostgreSQL, Redis, dan MinIO sendiri, isi `.env`, lalu `make run`.

Perintah yang tersedia: `make fmt`, `make vet`, `make test`, `make test-race`, `make swag`, `make build`, `make docker-up`.

Generate ulang Swagger setelah mengubah annotation:

```bash
make swag
```

## Environment variable

Yang penting: `APP_ENV`, `APP_PORT`, `SWAGGER_HOST`, `DATABASE_URL`, `REDIS_URL`, `CACHE_TTL_MINUTES`, `MAX_UPLOAD_MB`, `RATE_API_URL`.

Contoh:

```env
DATABASE_URL=postgres://postgres:postgres@localhost:5432/konversi_uang?sslmode=disable
REDIS_URL=redis://localhost:6379/0
```

Upload S3 opsional. Isi `S3_ACCESS_KEY` dan `S3_SECRET_KEY` untuk mengaktifkan `/api/v1/upload`; tanpa keduanya endpoint tersebut mengembalikan `503`. `S3_ENDPOINT` kosong = AWS S3, isi `http://host:9000` untuk S3 lokal.

## CI/CD

### CI (`.github/workflows/ci.yml`)

Berjalan pada push/PR ke `main`:

1. Cek `gofmt`
2. `go vet ./...`
3. Regenerate Swagger lalu `git diff --exit-code -- docs` (docs harus selalu sinkron)
4. `go test -race -coverprofile=coverage.out ./...`
5. Verifikasi `docker build`

### CD (`.github/workflows/cd.yml`)

Berjalan pada push ke `main` (atau manual lewat `workflow_dispatch`):

1. Build image multi-stage dan push ke `ghcr.io/weihp-3/backend-konversi-mata-uang` dengan tag `latest` dan `sha-<commit>`
2. Sinkronkan isi `deployments/dokploy.compose.yml` ke service Compose Dokploy melalui `POST /api/compose.update` dengan `sourceType: "raw"` (jadi compose memang RAW, bukan dari Git/template)
3. Trigger `POST /api/compose.redeploy`

Image di-pull ulang oleh Dokploy (`pullImages: true`) sebelum container direstart.

### Setup sekali di Dokploy

1. Buat API key di **Settings → Profile → API/CLI Keys**.
2. Buat Compose service dengan source `raw`. Contoh via API (isi variabel dulu):

```bash
jq -n \
  --arg name "backend-konversi-mata-uang" \
  --arg environmentId "ID_ENVIRONMENT_KAMU" \
  --rawfile compose deployments/dokploy.compose.yml \
  '{name: $name, environmentId: $environmentId, sourceType: "raw", composeType: "docker-compose", composeFile: $compose}' \
  > /tmp/compose-create.json

curl -X POST "https://DOKPLOY_DOMAIN/api/compose.create" \
  -H "x-api-key: DOKPLOY_API_KEY" \
  -H "Content-Type: application/json" \
  -d @/tmp/compose-create.json
```

3. Simpan di GitHub repo → **Settings → Secrets and variables → Actions**:
   - Variables: `DOKPLOY_URL` (contoh `https://dokploy.example.com`, tanpa trailing `/`), `DOKPLOY_COMPOSE_ID` (ID dari langkah 2)
   - Secret: `DOKPLOY_API_KEY`
4. Hubungkan service `postgresql` dan `redis` ke service backend agar `DATABASE_URL` dan `REDIS_URL` tersedia. (Opsional) set `SWAGGER_HOST`, `CACHE_TTL_MINUTES`, `MAX_UPLOAD_MB`, `RATE_API_URL`.
5. Tambahkan domain di tab Domains Dokploy untuk mengakses API dari internet, lalu set `SWAGGER_HOST` sesuai domain tersebut.

> GHCR image harus bisa di-pull oleh Dokploy. Jika repo private, buat PAT dengan scope `read:packages` dan daftarkan sebagai registry credential di Dokploy. Untuk repo public, langsung bisa.

## Testing Postman

Import `postman/backend-konversi-mata-uang.postman_collection.json`, lalu set variable `baseUrl`:

- Lokal: `http://localhost:8080`
- Deploy: `https://domain-dokploy-kamu`

Setiap request punya test sederhana: status 2xx dan `success == true`. Koleksi ini berisi health check, konversi valid/invalid, daftar kurs, riwayat, upload CSV, dan Swagger UI.

## Catatan

- migration tabel dijalankan otomatis saat startup (`AutoMigrate`).
- Jika Redis mati, aplikasi tetap mencoba mengambil kurs langsung dari provider (degradasi), tetapi `/health` akan melaporkan `DOWN`.
- File upload dibatasi `MAX_UPLOAD_MB` (default 5 MB) dan hanya `.csv`, `.json`, `.txt`.
