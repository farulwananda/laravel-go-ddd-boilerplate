# laravelgo-ddd-boilerplate

Boilerplate API backend di [Laravel for Go](https://laravel.com/go/docs) (v0.4.0, Go 1.27) dengan struktur DDD modular. Ini port dari `laravel-ddd-boilerplate` (PHP) dengan fitur yang sama:

- **auth**: daftar, login, login Google, lupa/reset password, access token + refresh token, peran dan izin.
- **catalog**: kategori dan produk, stok, log aktivitas.
- **order**: pesanan dengan reservasi stok, kedaluwarsa otomatis, email pembayaran berhasil.
- **payment**: DOKU Virtual Account dan QRIS, webhook notifikasi, cek status berkala.

Aturan kerja dan struktur kode ada di [AGENTS.md](AGENTS.md).

## Menjalankan

```bash
cp .env.example .env
go run . key:generate
# isi API_KEY (dikirim klien lewat header X-Api-Key) dan FRONTEND_URL
go run . migrate
go run . auth:sync-roles
go run . db:seed        # opsional: data contoh
go run .                # server API
```

Di produksi, queue dan scheduler juga harus jalan:

```bash
go run . queue:work
go run . schedule:work
```

## Endpoint

Semua respons memakai envelope `{code, success, message, data?, meta?, server_time}`.

| Prefix | Isi | Syarat |
| --- | --- | --- |
| `/api/v1` | auth, katalog, pesanan, pembayaran untuk pelanggan | header `X-Api-Key`; rute pengguna butuh `Authorization: Bearer <access token>` |
| `/api/backoffice/v1` | pengguna dan peran, katalog, pesanan, pembayaran untuk staf | `X-Api-Key`, access token, izin `backoffice.access` |
| `/api/webhooks` | notifikasi DOKU | tanda tangan DOKU |
| `/up` | health check | — |

Daftar lengkap: `go run . route:list`. `POST` pesanan dan pembayaran menerima header `Idempotency-Key`.

## Perintah

| Perintah | Jadwal |
| --- | --- |
| `auth:sync-roles` | setiap deploy (sesudah `migrate`) |
| `auth:prune-tokens` | harian |
| `activity:prune` | harian |
| `orders:expire` | tiap menit |
| `payments:check-pending` | tiap 5 menit |

## Docker

Satu image menjalankan tiga peran lewat `docker/entrypoint.sh`: `web` (menjalankan `migrate --force` dan `auth:sync-roles` bila `RUN_MIGRATIONS=true`), `worker` (queue) dan `scheduler`.

```bash
docker compose up -d --build
```

`docker-compose.yml` memakai network eksternal `dokploy-network`; buat dulu (`docker network create dokploy-network`) atau hapus bagian itu bila tidak memakai Dokploy.

## Tes

```bash
gofmt -l . && go vet ./... && go test ./...
```

`tests/architecture` memeriksa batas antarmodul; `tests/feature` menguji API, perintah dan integrasi (DOKU, Google, SMTP2GO) dengan fake HTTP.

## Lisensi

MIT, lihat [LICENSE.md](LICENSE.md).
