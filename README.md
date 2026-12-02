# Campaign-to-CRM Tracker

[![Verify](https://github.com/EkaYahya/campaign-to-crm-tracker/actions/workflows/verify.yml/badge.svg)](https://github.com/EkaYahya/campaign-to-crm-tracker/actions/workflows/verify.yml)

**Lacak calon mitra dari klik iklan sampai Deal.** Studi kasus full-stack oleh [Eka Yahya](https://github.com/EkaYahya), dengan Kopi Reka sebagai brand fiktif dan `demo_kemitraan` sebagai campaign demo.

[Tangkapan layar](#tangkapan-layar-demo) · [Demo 90 detik](#demo-90-detik) · [Studi kasus](docs/case-study.md) · [Arsitektur](#arsitektur) · [Kontrak CRM](docs/crm-integration.md) · [Jalankan lokal](#jalankan-lokal)

**Next.js App Router · TypeScript · Tailwind CSS · Go net/http · PostgreSQL · Docker Compose**

## Tangkapan layar demo

### Landing page kemitraan

![Landing page Kopi Reka dengan formulir nama dan WhatsApp untuk calon mitra](docs/assets/landing-desktop.png)

Calon mitra membuka landing page dari iklan dan mengisi formulir konsultasi.

### Dashboard campaign setelah Deal

![Dashboard dengan filter Meta dan demo_kemitraan. Nara Contoh berstatus Sent dan Deal, dan KPI Deal menunjukkan tiga.](docs/assets/dashboard-deal.png)

Lead fiktif **Nara Contoh** masuk dari `meta / paid_social / demo_kemitraan`, terkirim ke CRM, lalu ditandai **Deal**. KPI Deal pada filter ini naik dari **2 ke 3**.

<details>
<summary>Lihat tangkapan layar konfirmasi di ponsel</summary>

<br>
<img src="docs/assets/lead-confirmation-mobile.png" width="340" alt="Landing page Kopi Reka di ponsel dengan pesan Terima kasih setelah formulir dikirim">

</details>

## Masalah yang diselesaikan

Tim marketing bisa menghitung berapa banyak formulir yang masuk, tetapi sulit mengetahui iklan mana yang akhirnya menghasilkan Deal ketika tim sales bekerja di CRM. Tracker ini menghubungkan atribusi iklan dengan status CRM. Laporan bisa difilter menurut sumber dan campaign, sehingga tim dapat menelusuri lead yang menghasilkan Deal.

| Yang bisa dicoba | Keputusan teknis |
| --- | --- |
| Buka landing page dari URL campaign dan kirim formulir | Lima parameter UTM bertahan di sesi tab. Event `dataLayer` membawa nama campaign saja. |
| Submit nomor yang sama dengan format `08…`, `628…`, atau `+628…` | PostgreSQL hanya menyimpan satu lead per brand dan nomor kanonis, beserta satu pekerjaan sinkronisasi. Atribusi submit pertama dipertahankan. |
| Ikuti lead dari inbox AE sampai Deal | Dashboard membaca status CRM dan menghitung ulang total Deal setelah follow-up. |
| Simulasikan gangguan CRM | Worker mencoba ulang kegagalan sementara dengan jeda bertahap dan kunci idempotensi yang sama. |

## Demo 90 detik

1. Buka [landing page dengan UTM Meta](http://localhost:3000/?utm_source=meta&utm_medium=paid_social&utm_campaign=demo_kemitraan). Untuk menguji sesi, hapus query dari URL dan buka ulang landing page di tab yang sama sebelum mengisi form.
2. Masukkan nama fiktif dan nomor contoh `081234567899`. Klik **Minta konsultasi gratis**.
3. Buka [dashboard](http://localhost:3000/dashboard) dan masuk dengan `admin@demo.id` / `Demo123!`. Filter sumber **meta** dan campaign **demo_kemitraan**. Klik **Perbarui laporan** bila lead masih menunggu sinkronisasi.
4. Setelah status sinkronisasi menjadi **Sent**, klik **Tandai dihubungi**, lalu **Tandai Deal**. Lead tetap berada di campaign yang sama dan KPI Deal bertambah satu.
5. Kirim ulang nomor yang sama sebagai `+62 812-3456-7899`. Konfirmasi publik tetap sama dan laporan tetap menghitung satu lead untuk nomor tersebut.

Seed demo mencakup tiga lead fiktif pada tahap **Baru**, **Dihubungi**, dan **Deal**. Gunakan nomor contoh lain bila alur sudah pernah dicoba pada database yang sama.

## Arsitektur

```mermaid
flowchart LR
  Landing["Landing Next.js<br/>Form + UTM"] --> Intake["API Go<br/>Validasi + deduplikasi"]
  Intake -->|Satu transaksi| DB[("PostgreSQL<br/>leads + sync_jobs")]
  DB --> Worker["Worker Go<br/>Klaim job + retry"]
  Worker --> CRM["CRM demo<br/>atau adapter HTTP"]
  CRM --> Status["Status CRM<br/>Baru, Dihubungi, Deal"]
  Status --> Report["Dashboard<br/>Filter sumber + campaign"]
  DB --> Report
```

Source code utama ada di [frontend Next.js](web/app), [API Go](api/main.go), [worker sinkronisasi](api/worker.go), dan [migrasi PostgreSQL](api/migrations). Batas MVP dan alasan pemilihan antrean PostgreSQL dibahas di [studi kasus portofolio](docs/case-study.md).

## Jalankan lokal

Buka terminal PowerShell di VS Code. Pastikan Docker Desktop dan Compose aktif.

```powershell
git clone https://github.com/EkaYahya/campaign-to-crm-tracker.git
cd campaign-to-crm-tracker
Copy-Item .env.example .env
docker compose up --build
```

| Layanan | Alamat |
| --- | --- |
| Landing page | [localhost:3000](http://localhost:3000) |
| Dashboard admin | [localhost:3000/dashboard](http://localhost:3000/dashboard) |
| Health API Go | [localhost:8080/health](http://localhost:8080/health) |

API menjalankan migrasi dan seed secara otomatis. Untuk melihat retry secara manual, set `DEMO_FAIL_FIRST_ATTEMPT=true` di `.env`, jalankan `docker compose up -d api`, dan submit nomor baru.

<details>
<summary>Build web dari host bila registry npm di Docker mengalami gangguan</summary>

```powershell
cd web
npm.cmd ci
$env:API_INTERNAL_URL = 'http://api:8080'
npm.cmd run build
cd ..
# Set USE_PREBUILT_WEB=true pada .env
docker compose up --build
```

Build ulang di host setelah mengubah kode web selama opsi ini aktif. Default `USE_PREBUILT_WEB=false` menjalankan instalasi paket dan build di Docker.

</details>

## Pengujian

```powershell
docker compose --profile test run --rm api-test
```

| Skenario | Hasil yang diperiksa |
| --- | --- |
| Dua submit bersamaan dengan format nomor berbeda | Satu lead, satu job, respons sama, dan satu set UTM dari submit pemenang |
| CRM gagal sementara dan dicoba ulang | `Failed` menjadi `Sent`. Adapter HTTP memakai ID lead yang sama saat mengirim ulang. |
| AE menyelesaikan follow-up | Transisi ke Deal terlihat pada laporan campaign terfilter |
| CRM HTTP mengirim callback | Callback memperbarui status lead yang sudah dikirim |

Tes unit, dua tes integrasi PostgreSQL, build Go, typecheck, dan build Next.js sudah lulus. Uji browser pada Compose juga memeriksa bahwa UTM tetap tersimpan setelah query URL dihapus, event analytics hanya membawa nama campaign, dan KPI Deal naik setelah follow-up. [Kode tes integrasi](api/main_test.go)

## Integrasi CRM

Demo berjalan dengan inbox dan AE fiktif. Adapter HTTP diuji dengan server simulasi. Integrasi ke CRM referensi masih menunggu verifikasi endpoint intake dan jalur update status. [Status verifikasi dan kontrak CRM](docs/crm-integration.md)
