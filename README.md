# Task CLI — Task Tracker (Golang)

Task CLI adalah aplikasi **Command Line Interface (CLI)** sederhana untuk mengelola tugas (*task tracker*) yang dibuat menggunakan **Golang**.  
Project ini dibuat sebagai implementasi dari challenge **Task Tracker** di roadmap.sh.

🔗 Referensi project:  
https://roadmap.sh/projects/task-tracker

---

## 📌 Deskripsi

Aplikasi ini memungkinkan pengguna untuk mengelola daftar tugas langsung dari terminal, seperti:

- Menambahkan tugas baru
- Memperbarui deskripsi tugas
- Menghapus tugas
- Mengubah status tugas (`todo`, `in-progress`, `done`)
- Menampilkan semua tugas
- Menampilkan tugas berdasarkan status

Semua data tugas disimpan dalam file **JSON** secara lokal.

---

## 🧰 Teknologi

- **Bahasa:** Go (Golang)
- **Tipe Aplikasi:** CLI (Command Line Interface)
- **Penyimpanan Data:** File JSON
- **Dependency:** Standard library Go

---

## 🚀 Fitur

| Command | Deskripsi |
|-------|-----------|
| `add` | Menambahkan tugas baru |
| `update` | Mengubah deskripsi tugas |
| `delete` | Menghapus tugas |
| `mark-in-progress` | Mengubah status menjadi in-progress |
| `mark-done` | Mengubah status menjadi done |
| `list` | Menampilkan semua tugas |
| `list todo` | Menampilkan tugas dengan status todo |
| `list in-progress` | Menampilkan tugas dengan status in-progress |
| `list done` | Menampilkan tugas dengan status done |

---

## 📦 Instalasi

1. Clone repository:

```bash
git clone https://github.com/<USERNAME>/<REPO_NAME>.git
cd <REPO_NAME>
