# laravel-go-ddd-boilerplate

Boilerplate API backend (tanpa frontend) di [Laravel for Go](https://laravel.com/go/docs) v0.4.0 dan Go 1.27, dengan struktur DDD modular. Versi lain dengan fitur dan struktur yang sama: [laravel-ddd-boilerplate](https://github.com/farulwananda/laravel-ddd-boilerplate) (PHP) dan [laravel-rust-ddd-boilerplate](https://github.com/farulwananda/laravel-rust-ddd-boilerplate) (Rust).

Aturan kerja lengkap (untuk manusia dan agent AI) ada di [AGENTS.md](AGENTS.md).

## Fitur

| Modul | Isi |
| --- | --- |
| `auth` | daftar, login, login Google, lupa/reset password, access token + refresh token, peran dan izin |
| `catalog` | kategori dan produk, stok, log aktivitas perubahan staf |
| `order` | pesanan dengan reservasi stok, kedaluwarsa otomatis, email kuitansi |
| `payment` | Virtual Account dan QRIS lewat gateway pembayaran (implementasi bawaan: DOKU), webhook, cek status berkala |

Bersama untuk semua modul: envelope respons yang seragam, `X-Api-Key`, idempotency key, CORS dan trusted host, public id ULID, pesan bahasa Indonesia, mail lewat SMTP2GO, dan file lewat S3.

## Struktur folder

```text
modules/<modul>/              satu modul bisnis (auth, catalog, order, payment)
  <modul>.go                  permukaan publik: izin, pesan JSON berversi (order.paid.v1), fungsi untuk modul lain
  domain/                     model, status, aturan dan error domain (tanpa HTTP)
  application/                use case (PlaceOrder, ExpireOrders), settings, listener, handler pesan, mail
  client/                     channel pelanggan  (/api/v1): route, form + validasi, resource, handler
  backoffice/                 channel staf       (/api/backoffice/v1): idem
  webhooks/                   channel webhook    (/api/webhooks): idem
  console/                    perintah modul dan jadwalnya
  google/, doku/              adapter layanan eksternal di balik interface domain
shared/                       kernel bersama, tidak mengimpor modul mana pun
  api/                        envelope, error, paginasi, middleware (app key, CORS, idempotency, normalisasi)
  rules/                      aturan validasi dengan pesan bahasa Indonesia
  publicid/                   public id ULID untuk model
  activity/                   log aktivitas
  smtp2go/                    transport mail SMTP2GO
  messaging/                  outbox: pencatatan, relay, dan pengiriman pesan antarmodul
routes/api.go                 memasang channel tiap modul di bawah prefix-nya
commands/, listeners/         daftar semua perintah, jadwal, listener, dan handler pesan (messages:relay, messages:prune)
services/services.go          membaca .env menjadi settings tiap modul
bootstrap/app.go              middleware, mailer, driver database, dan opsi aplikasi
database/                     migrations/, factories/, seeders/
resources/views/mails/        template email
tests/                        feature/ (tes HTTP) dan architecture/ (batas antarmodul)
```

### Taruh di mana?

| Yang mau ditambah | Tempatnya | Contoh |
| --- | --- | --- |
| Validasi request | struct form dengan method `Rules()` di paket channel; aturannya dari `shared/rules` | `modules/auth/client/forms.go` |
| Bentuk respons (resource) | struct `xxxResource` + `newXxxResource` di paket channel | `modules/catalog/backoffice/resources.go` |
| Endpoint baru | handler + `Routes()` di paket channel; channel baru dipasang di `routes/api.go` | `modules/order/client/client.go` |
| Filter daftar (`?search=`) | struct filter yang dibaca lewat `r.Query` | `modules/payment/backoffice/backoffice.go` |
| Use case | fungsi di `application/` | `modules/order/application/place.go` |
| Model dan aturan bisnis | `domain/` | `modules/order/domain/order.go` |
| API untuk modul lain | root modul | `modules/catalog/stock.go` |
| Pesan dan handler | struct pesan di root modul, dicatat dengan `messaging.Record` di transaksi yang mengubah data; handler didaftarkan dengan `messaging.Handle` di `listeners.Messages` | `order.OrderExpired` |
| Perintah dan jadwal | `console/` modul | `modules/order/console/console.go` |
| Izin | konstanta di root modul, peran di `modules/auth/domain/role.go` | `catalog.PermissionManage` |
| Setting dari `.env` | struct `Settings` modul + `services/services.go` + `.env.example` | `modules/order/application/settings.go` |
| Integrasi layanan luar | paket adapter di modul, di balik interface domain | `modules/payment/doku` |
| Tabel, factory, seeder | `database/` | `database/migrations` |
| Tes | `tests/feature` | `tests/feature/orders_test.go` |

Modul lain hanya dipakai lewat root-nya (`app/modules/<modul>`), tidak lewat subpaketnya. `tests/architecture` memeriksa aturan ini.

### Siap dipindah ke bahasa lain

Batas modul dibuat cukup ketat supaya satu modul bisa ditulis ulang di bahasa lain (misalnya [versi PHP](https://github.com/farulwananda/laravel-ddd-boilerplate) atau [Rust](https://github.com/farulwananda/laravel-rust-ddd-boilerplate)) dan dijalankan sebagai layanan sendiri tanpa mengubah modul lain:

- **Satu arah, tanpa siklus.** Modul memanggil root modul yang menjadi dependensinya (payment → order → catalog, auth) dan hanya mendengar balik lewat pesan, yang dipasang di `listeners/` sehingga tidak ada modul yang mengimpor modul yang bergantung padanya. Pengecualian: tabel peran di `auth/domain` yang membaca nama izin tiap modul.
- **Kontrak dan pesan berisi nilai sederhana**: string, angka, bool, `time.Time`, public id; bukan model `domain`.
- **Tidak ada transaksi yang melintasi dua modul.** Pesan dicatat ke tabel `outbox_messages` di transaksi yang sama dengan perubahannya, lalu diteruskan ke handler lewat queue setelah commit (`messages:relay` tiap menit mengulang yang terlewat). Setiap handler dijalankan paling tidak sekali dan dicatat di `processed_messages`, jadi pengulangan dilewati. Contoh: Order tidak lagi memotong stok di dalam transaksinya; Catalog memesan stok di transaksinya sendiri, dan stok dikembalikan bila order gagal dibuat atau lewat `order.expired.v1`.
- **Layanan di bahasa lain** membaca `outbox_messages` berurutan per `id` dan mencatat yang sudah ditangani di `processed_messages` dengan nama konsumennya sendiri; ia memakai database yang sama sampai datanya perlu dipisah. Nama tabel, kolom, dan pesan sama dengan versi PHP dan Rust.

## Menjalankan

```bash
cp .env.example .env
go run . key:generate
# isi API_KEY (dikirim klien lewat header X-Api-Key) dan FRONTEND_URL
go run . migrate
go run . auth:sync-roles
go run . db:seed        # opsional: akun staf dan katalog contoh, password "password"
go run .                # server API
```

Lokal memakai SQLite (`storage/database.sqlite`); untuk produksi isi `DATABASE_URL` dengan MySQL. Queue dan scheduler juga harus jalan:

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
| `/api/webhooks` | notifikasi gateway pembayaran | tanda tangan gateway |
| `/up` | health check | — |

Daftar lengkap: `go run . route:list`. `POST` pesanan dan pembayaran menerima header `Idempotency-Key`.

### Login Google

`POST /api/v1/auth/google` menerima `{"id_token": "...", "device_name": "..."}`. `id_token` adalah ID token dari Google Sign-In (di web: `credential` dari `google.accounts.id`), bukan access token. API memeriksa tanda tangan Google, audience (`GOOGLE_CLIENT_ID`), penerbit, masa berlaku, dan `email_verified`; bila `GOOGLE_CLIENT_ID` kosong, semua login Google ditolak.

Bila email itu sudah terdaftar tetapi belum pernah diverifikasi, akun ditautkan ke Google, kata sandinya dihapus, dan semua tokennya dicabut, karena pendaftarnya belum tentu pemilik email. Akun yang emailnya sudah terverifikasi tetap memakai kata sandinya.

## Perintah

| Perintah | Kapan |
| --- | --- |
| `auth:sync-roles` | setiap deploy, sesudah `migrate` |
| `auth:prune-tokens` | harian |
| `activity:prune` | harian |
| `messages:prune` | harian (pesan dan catatan proses lebih dari 30 hari) |
| `messages:relay` | tiap menit (pesan yang belum diteruskan) |
| `orders:expire` | tiap menit |
| `payments:check-pending` | tiap 5 menit |

## Docker

Satu image menjalankan tiga peran lewat `docker/entrypoint.sh`: `web` (menjalankan `migrate --force` dan `auth:sync-roles` bila `RUN_MIGRATIONS=true`), `worker` (queue), dan `scheduler`.

```bash
docker compose up -d --build
```

`docker-compose.yml` memakai network eksternal `dokploy-network`; buat dulu (`docker network create dokploy-network`) atau hapus bagian itu bila tidak memakai Dokploy.

Isi `TRUSTED_PROXIES` dengan alamat atau network reverse proxy di depan API (untuk `dokploy-network`: subnet dari `docker network inspect dokploy-network`), atau `*` bila API hanya bisa dicapai lewat proxy itu. Bawaannya kosong: header `X-Forwarded-*` diabaikan, sehingga batas percobaan per IP menghitung semua klien di belakang proxy sebagai satu. Login juga dibatasi 5 percobaan per menit per email.

## Tes

```bash
gofmt -l . && go vet ./... && go test ./...
```

Tes tidak butuh `.env`: setiap tes memakai database SQLite in-memory sendiri, dan layanan luar (Google, gateway pembayaran, SMTP2GO) dipalsukan.

## Lisensi

MIT, lihat [LICENSE.md](LICENSE.md).
