# Catatan Pengerjaan dan Keamanan

Bahan presentasi. Setiap PR ikut memperbarui file ini: tambah satu baris di riwayat,
dan tambahkan kontrol keamanan baru kalau ada.

## 1. Alur kerja

Setiap pekerjaan mengikuti alur yang sama, termasuk perubahan dokumen.

```
Issue  ->  Branch dari main  ->  Commit  ->  Pull request (Closes #n)  ->  Review  ->  Merge
```

1. **Issue.** Berisi tujuan, checklist, dan kriteria selesai. Di-assign ke pemiliknya dan masuk project board.
2. **Branch.** Satu issue satu branch: `fitur/<nama>` untuk kode, `docs/<nama>` untuk dokumen.
   Tidak ada commit langsung ke `main`.
3. **Pull request.** Deskripsi berisi apa yang diubah, apa yang sudah dicek, dan `Closes #n`.
4. **Merge.** Setelah merge, issue tertutup otomatis, kartu di board pindah ke Done, dan branch dihapus.

Sebelum PR dibuka: `go vet ./...` dan `go test ./...` harus lolos, lalu aplikasi dijalankan dan dicek di browser.

## 2. Riwayat

| Tanggal | Issue | Branch | PR | Isi |
|---|---|---|---|---|
| 10 Des | — | `main` | — | Dokumen desain awal (commit pertama, sebelum aturan branch dipakai) |
| 12 Des | #10 | `docs/pembagian-tim` | #11 | Pembagian anggota, aturan branch dan PR, jadwal baru |
| 12 Des | #1 | `fitur/kerangka` | #12 | Kerangka Go, koneksi MySQL, fungsi bersama, `schema.sql`, `seed.sql` |
| 12 Des | #13 | `docs/catatan` | #14 | Catatan ini |

## 3. Keamanan

| Kontrol | Ancaman yang dicegah | Lokasi | Sejak |
|---|---|---|---|
| Timeout baca header, baca body, tulis, dan idle | Koneksi lambat yang sengaja menahan server (Slowloris) | `main.go`, `http.Server` | #12 |
| Body JSON maksimal 1 MB | Request raksasa yang menghabiskan memori | `render.go`, `readJSON` | #12 |
| Field JSON yang tidak dikenal ditolak | Mass assignment, misalnya mengirim `"role":"admin"` | `render.go`, `readJSON` | #12 |
| Pesan error umum ke user, detail hanya di log | Bocornya struktur database atau kode lewat pesan error | `render.go`, `render`, `writeError` | #12 |
| Folder `/static/` tidak menampilkan daftar isi | Orang luar melihat file apa saja yang ada di server | `main.go`, `staticFiles` | #12 |
| Template memakai `html/template` | XSS: teks dari user di-escape otomatis | `render.go` | #12 |
| Konfigurasi dan password di `.env`, file itu di-`.gitignore` | Password database dan admin ikut ter-upload ke GitHub | `.gitignore`, `.env.example` | #12 |
| Server mendengar di `127.0.0.1` secara default | Aplikasi development terbuka ke jaringan lain | `.env.example`, `ADDR` | #12 |

Rencana yang belum dikerjakan (lihat `docs/DESAIN.md` bagian 6 sampai 9):
password bcrypt, token session di-hash, cookie `HttpOnly` dan `SameSite`, CSRF,
header keamanan, rate limit login, query berparameter, cek role admin, cek pemilik data,
anti bentrok booking dengan transaksi, timeout API eksternal.

## 4. Pertanyaan yang mungkin muncul

**Kenapa tidak pakai framework?**
`net/http` di Go sudah mendukung route dengan method dan parameter (`GET /rooms/{id}`).
Lebih sedikit dependensi berarti lebih sedikit kode pihak ketiga yang perlu dipercaya.

**Kenapa file dipisah per anggota?**
Supaya tiga orang bisa bekerja paralel tanpa sering konflik saat merge.
File bersama hanya diubah satu orang.

**Kenapa seed memakai `CURDATE()`?**
Supaya data contoh selalu punya satu booking yang sudah lewat dan satu yang mendatang,
kapan pun database diimpor ulang.
