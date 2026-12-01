# MongoDB Service Manager

![MongoDB Service Manager](winres/app.png)

Aplikasi GUI sederhana untuk mengelola service MongoDB di Windows. Dibuat dengan Go dan framework [go-gui](https://github.com/go-gui-org/go-gui).

## 📋 Deskripsi

MongoDB Service Manager adalah aplikasi desktop Windows yang memudahkan pengelolaan service MongoDB lokal tanpa perlu menggunakan command line. Aplikasi ini menyediakan antarmuka grafis yang intuitif untuk memulai, menghentikan, dan memantau status MongoDB.

### ✨ Fitur Utama

- **GUI Modern & Intuitif** - Antarmuka pengguna yang bersih dan mudah digunakan
- **Start/Stop Service** - Kontrol service MongoDB dengan satu klik
- **Status Real-time** - Monitoring status service secara langsung
- **Auto-detect MongoDB** - Otomatis mendeteksi lokasi MongoDB di folder `bin`
- **Data Management** - Otomatis membuat direktori data jika belum ada
- **Port Configuration** - Default port 27017 (standar MongoDB)
- **Operation Logging** - Menampilkan log operasi terakhir dengan timestamp
- **Lightweight** - Aplikasi ringan tanpa dependency eksternal

## 🚀 Cara Instalasi

### Prasyarat

- Windows OS (7/8/10/11)
- MongoDB binary (mongod.exe) harus ada di folder `bin`

### Struktur Folder

```
mongogo/
├── bin/
│   └── mongod.exe          # MongoDB server executable
├── data/
│   └── db/                 # Database files (auto-created)
├── winres/
│   └── app.png             # Application icon
├── mongogo.exe             # Release version (no console)
├── mongogo-debug.exe       # Debug version (with console)
└── README.md
```

### Instalasi MongoDB

1. Download MongoDB Community Server dari [mongodb.com](https://www.mongodb.com/try/download/community)
2. Extract file dan copy `mongod.exe` ke folder `bin/`
3. Jalankan `mongogo.exe`

## 🔧 Build dari Source

### Prasyarat Build

- Go 1.27.4 atau lebih tinggi
- Git

### Langkah Build

1. Clone repository:
```bash
git clone <repository-url>
cd mongogo
```

2. Download dependencies:
```bash
go mod download
```

3. Build menggunakan script:
```bash
build.bat
```

Script akan membuat dua executable:
- `mongogo.exe` - Versi release (tanpa console window)
- `mongogo-debug.exe` - Versi debug (dengan console untuk troubleshooting)

### Build Manual

```bash
# Release version (no console)
go build -ldflags="-H windowsgui" -o mongogo.exe

# Debug version (with console)
go build -o mongogo-debug.exe
```

## 📖 Cara Penggunaan

1. **Jalankan Aplikasi**
   - Double-click `mongogo.exe`
   - Atau jalankan via command line untuk melihat error messages

2. **Start Service**
   - Klik tombol **▶ Start** untuk memulai MongoDB
   - Service akan berjalan di port 27017 (default)
   - Data akan disimpan di folder `data/db/`

3. **Stop Service**
   - Klik tombol **⏹ Stop** untuk menghentikan MongoDB
   - Semua koneksi akan ditutup dengan aman

4. **Refresh Status**
   - Klik tombol **↻ Refresh** untuk memperbarui status service

## 🎨 Fitur UI

### Status Badge
- **RUNNING** (Hijau) - Service aktif dan berjalan
- **STOPPED** (Merah) - Service tidak aktif

### Service Information Panel
Menampilkan informasi:
- Nama service: MongoDB
- Port default: 27017
- Status real-time dengan indikator visual

### Last Operation Log
- Mencatat operasi terakhir
- Timestamp operasi
- Pesan error (jika ada)

## ⚙️ Konfigurasi

### Port Configuration
Default port adalah **27017**. Untuk mengubah port, edit variabel `Port` di `main.go`:

```go
app := &App{
    Port: "27017", // Ubah sesuai kebutuhan
}
```

### Data Directory
Data MongoDB disimpan di `<executable-directory>/data/db/`. Untuk mengubah lokasi, edit fungsi `startMongoDB()`.

## 🐛 Troubleshooting

### MongoDB tidak ditemukan
**Masalah:** Aplikasi menampilkan "MongoDB not found in bin folder"

**Solusi:**
- Pastikan `mongod.exe` ada di folder `bin/`
- Periksa path menggunakan `mongogo-debug.exe`

### Port sudah digunakan
**Masalah:** MongoDB gagal start karena port 27017 sudah digunakan

**Solusi:**
- Hentikan aplikasi lain yang menggunakan port tersebut
- Atau ubah port di konfigurasi

### Permission Denied
**Masalah:** Error saat membuat folder data

**Solusi:**
- Jalankan aplikasi sebagai Administrator
- Periksa permission folder aplikasi

### Service tidak berhenti
**Masalah:** Tombol Stop tidak bekerja

**Solusi:**
- Gunakan Task Manager untuk kill process `mongod.exe`
- Restart aplikasi

## 📝 Dependencies

- [go-gui](https://github.com/go-gui-org/go-gui) v0.100.1 - Cross-platform GUI framework
- Go standard library

## 🤝 Kontribusi

Kontribusi selalu welcome! Silakan:

1. Fork repository
2. Buat branch baru (`git checkout -b feature/AmazingFeature`)
3. Commit perubahan (`git commit -m 'Add some AmazingFeature'`)
4. Push ke branch (`git push origin feature/AmazingFeature`)
5. Buat Pull Request

## 📄 Lisensi

Project ini bersifat open source. Silakan gunakan sesuai kebutuhan.

## 🔗 Resources

- [MongoDB Documentation](https://docs.mongodb.com/)
- [Go Documentation](https://golang.org/doc/)
- [go-gui Framework](https://github.com/go-gui-org/go-gui)

## 📧 Kontak & Support

Jika ada pertanyaan atau masalah, silakan buat issue di repository ini.

---

**Made with ❤️ using Go and go-gui**
