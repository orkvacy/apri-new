# Contributing: APRI Platform

## Alur kerja

1. Ambil tugas dari `docs/status.md`. Tulis nama kamu dan branch-nya di sana sebelum mulai.
2. Fitur baru? Pastikan ada spec + plan yang disetujui di `docs/specs/`. Belum ada? Tulis dulu.
3. Buat branch dari `main`.
4. Kerjakan, commit kecil-kecil.
5. Jalankan semua cek (lihat "Sebelum PR").
6. Buka PR, minta review ke anggota tim lain.
7. Setelah merge: update `docs/status.md`.

## Nama branch

| Jenis | Format | Contoh |
|---|---|---|
| Fitur | `feat/<nama>` | `feat/fase-2-course` |
| Perbaikan | `fix/<nama>` | `fix/redirect-slug-lama` |
| Dokumen | `docs/<nama>` | `docs/setup-windows` |
| Lainnya | `chore/<nama>` | `chore/update-deps` |

## Commit

[Conventional Commits](https://www.conventionalcommits.org/), bahasa bebas (ID/EN) asal konsisten per PR:

```
feat(api): endpoint daftar webinar
fix(web): fallback judul EN kosong
docs: catat D-009 pilihan library PDF
```

- Tambahkan file satu per satu (`git add path/file`), bukan `git add .`.
- Jangan pernah commit `.env`, kredensial, atau dump database.

## Sebelum PR

```bash
cd apps/api && go vet ./... && go test -p 1 ./...
cd apps/web && npm run lint && npm test && npm run build
cd apps/web && npx playwright test          # bila menyentuh UI
```

## Isi deskripsi PR

- Apa yang berubah dan kenapa (link ke spec/plan).
- Apa yang dicari dan dipakai ulang (komponen Acadia, helper, resource).
- Cara menguji.
- Dokumen yang ikut diubah (`status.md`, `decision.md`, dll.).

## Review

- Minimal 1 approval sebelum merge ke `main`.
- Reviewer cek: sesuai spec, aturan di `CLAUDE.md`, tes ada, docs ikut diperbarui.
