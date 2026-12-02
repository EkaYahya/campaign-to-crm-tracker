# Kontrak integrasi CRM

[Kembali ke README](../README.md)

## Status verifikasi

Tracker memakai CRM demo secara default. Adapter generik HTTP diuji terhadap server simulasi, termasuk retry setelah respons `503`, kunci idempotensi, dan callback Deal.

README CRM referensi menjelaskan aplikasi Next.js/MySQL, sesi server, kontrol akses berbasis peran, dan deduplikasi WhatsApp + brand. Endpoint intake antarlayanan, autentikasi, field wajib, dan cara CRM mengirim status Deal masih perlu diverifikasi pada implementasi CRM. [CRM Perusahaan Franchise](https://github.com/EkaYahya/CRM-Perusahaan-Franchise)

## Pengiriman dari tracker

Aktifkan `CRM_MODE=http` setelah endpoint dan pemetaan field disepakati. Atur `CRM_INTAKE_URL`, `CRM_TOKEN`, dan `CRM_CALLBACK_TOKEN` di environment API.

Tracker mengirim POST JSON ke `CRM_INTAKE_URL` dengan `Authorization: Bearer <CRM_TOKEN>` dan `Idempotency-Key: <lead_id>`. Gunakan HTTPS di luar demo lokal.

```json
{
  "lead_id": "00000000-0000-4000-8000-000000000004",
  "brand": "Kopi Reka",
  "name": "Maya Contoh",
  "whatsapp": "6281234567898",
  "utm_source": "meta",
  "utm_medium": "paid_social",
  "utm_campaign": "demo_kemitraan",
  "utm_content": "",
  "utm_term": ""
}
```

CRM harus mengaitkan lead dengan ID eksternal yang unik atau menjamin deduplikasi berdasarkan brand dan nomor kanonis. Adapter saat ini menandai `2xx` dan `409` sebagai `Sent`. Endpoint intake perlu memastikan `409` hanya dipakai untuk replay yang menunjuk ke lead yang sudah diterima. Tracker mencoba ulang gangguan jaringan, `429`, dan `5xx` dengan backoff hingga 32 detik. Kesalahan HTTP lain ditahan sebagai `Failed`.

## Status dari CRM

CRM mengirim `POST /api/crm/status` ke API Go dengan `Authorization: Bearer <CRM_CALLBACK_TOKEN>`. Gunakan ID eksternal dari intake agar status bisa dikaitkan kembali ke campaign yang tepat.

```json
{
  "lead_id": "00000000-0000-4000-8000-000000000004",
  "status": "Deal",
  "ae_name": "Alya Putri"
}
```

Status yang diterima adalah `Baru`, `Dihubungi`, dan `Deal`. Callback Deal dapat dikirim ulang. Update lama dengan status yang lebih rendah tidak mengubah Deal yang sudah tercatat.

## Endpoint tracker

| Endpoint | Akses | Fungsi |
| --- | --- | --- |
| `POST /api/leads` | Publik | Simpan lead dan pekerjaan sinkronisasi |
| `POST /api/admin/login` | Publik | Buat sesi admin |
| `GET /api/admin/session` | Admin | Periksa sesi |
| `GET /api/admin/report?source=&campaign=` | Admin | KPI dan daftar lead terfilter |
| `POST /api/admin/status` | Admin | Follow-up inbox pada mode demo |
| `POST /api/admin/logout` | Admin | Hapus sesi |
| `POST /api/crm/status` | Token callback | Terima status CRM pada mode HTTP |
