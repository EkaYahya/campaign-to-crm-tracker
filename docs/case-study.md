# Studi kasus portofolio

[Kembali ke README](../README.md)

## Dari atribusi iklan ke hasil penjualan

- **Peran** — Eka Yahya, implementasi full-stack proyek portofolio.
- **Cakupan** — Satu landing page konsultasi, satu brand fiktif, satu campaign demo.
- **Pengguna** — Calon mitra mengisi formulir, Account Executive (AE) melakukan follow-up, dan tim marketing meninjau perolehan Deal.

Tim marketing perlu mengetahui sumber lead yang menghasilkan penjualan. Tantangannya adalah mempertahankan atribusi dari landing page, menghindari perhitungan ganda ketika lead mengirim ulang formulir, dan memasukkan hasil kerja AE kembali ke laporan marketing.

![Alur Kopi Reka dari landing page ke inbox AE hingga laporan campaign](assets/campaign-flow.svg)

## Keputusan yang bisa dibahas saat interview

| Pertanyaan | Jawaban dari implementasi |
| --- | --- |
| Bagaimana menangani dua submit pada waktu yang sama? | Constraint unik PostgreSQL pada `(brand, whatsapp)` menentukan submit yang menang. Hanya transaksi tersebut yang membuat lead dan job sinkronisasi. Keduanya di-commit bersama. |
| Atribusi mana yang dipakai ketika lead yang sama datang dari iklan lain? | UTM dari submit pertama yang berhasil membuat lead. Submit berikutnya tetap mendapat konfirmasi yang sama, sementara laporan menjaga atribusi semula. |
| Mengapa antrean berbasis PostgreSQL? | Lead dan job dapat ditulis dalam satu transaksi. Dengan volume MVP, worker bisa mengklaim job memakai `FOR UPDATE SKIP LOCKED` tanpa menambah layanan antrean terpisah. Lease 30 detik membuat job bisa diambil ulang bila proses berhenti. |
| Bagaimana menghadapi timeout CRM? | Worker mencoba lagi dengan backoff dan memakai UUID lead sebagai `Idempotency-Key`. CRM tujuan harus menyimpan kunci itu atau menyediakan jaminan deduplikasi yang setara. |
| Dari mana laporan mendapat angka Deal? | Dari status CRM pada `crm_records`. Inbox demo menulis status ke tabel itu. Mode HTTP menerima status lewat callback yang diautentikasi. |
| Data apa yang masuk analytics? | Nama event dan metadata campaign. Nama calon mitra dan nomor WhatsApp hanya dikirim ke sistem lead. |

## Bukti dari demo

Lead fiktif **Nara Contoh** dari `meta / paid_social / demo_kemitraan` muncul di laporan dengan status `Sent`. Saat AE mengubahnya dari **Baru** ke **Dihubungi** lalu **Deal**, KPI Deal pada filter Meta naik dari **2 ke 3**.

![Dashboard demo setelah Nara Contoh menjadi Deal pada filter Meta dan demo_kemitraan](assets/dashboard-deal.png)

Dalam pengujian terpisah, submit ulang nomor yang sama dalam format `+62` memberi konfirmasi yang sama dan tidak menambah lead unik.

Tes dengan PostgreSQL menjalankan dua submit secara bersamaan dan mengecek bahwa database memiliki satu lead dan satu job. Tes HTTP mensimulasikan respons `503`, memeriksa bahwa kedua percobaan menggunakan kunci idempotensi yang sama, lalu mengirim callback Deal. [Baca tesnya](../api/main_test.go)

## Cakupan dan pengembangan berikutnya

MVP memperlihatkan alur lengkap dengan data fiktif, login admin tunggal, satu brand, dan satu campaign. Pengembangan berikutnya bergantung pada kontrak CRM asli. Pilihan selanjutnya meliputi pemetaan brand dan AE, status yang lebih lengkap, serta pengukuran CPL dan biaya per Deal bila data biaya iklan tersedia. [Kontrak integrasi CRM](crm-integration.md)

## Ringkasan untuk CV

> Membangun Campaign-to-CRM Tracker dengan Next.js, Go, dan PostgreSQL untuk menelusuri lead kemitraan dari atribusi UTM hingga Deal. Menguji deduplikasi submit serentak, retry sinkronisasi CRM, dan pembaruan laporan campaign dengan tes integrasi PostgreSQL.
