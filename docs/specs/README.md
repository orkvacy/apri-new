# Specs & Plans: APRI Platform

Aturan: **tidak ada kode fitur tanpa spec dan plan yang sudah disetujui pemilik.**

## Isi folder

| File | Jenis | Status |
|---|---|---|
| [2026-12-10-apri-platform-design.md](2026-12-10-apri-platform-design.md) | Spec: PRD + desain seluruh platform | Draft; arsitektur A disetujui, poin **[usulan]** belum dikonfirmasi |
| [2026-12-10-fase-1-profil-fondasi-plan.md](2026-12-10-fase-1-profil-fondasi-plan.md) | Plan Fase 1 | Selesai (`a69dc0e`) |

## Penamaan

- Spec: `YYYY-MM-DD-<nama>.md`, berisi **apa** dan **kenapa**.
- Plan: `YYYY-MM-DD-<nama>-plan.md`, berisi **langkah implementasi** (task + checkbox).

## Alur

1. Tulis spec (boleh dibantu AI). Status: `Draft`.
2. Pemilik review → status `Disetujui`. Pertanyaan yang belum terjawab masuk `../open-question.md`.
3. Tulis plan dari spec. Pemilik review → `Disetujui`.
4. Implementasi per task; **centang checkbox** di plan saat task selesai, dan perbarui `../status.md`.
5. Selesai → status plan `Selesai` + hash commit/PR, dan perbarui tabel di atas.

## Template spec

```markdown
# <Nama fitur>

- Tanggal: YYYY-MM-DD
- Status: Draft | Disetujui | Selesai
- Pemilik:

## Tujuan
Masalah apa yang diselesaikan, untuk siapa.

## Di luar lingkup
Apa yang sengaja tidak dibuat.

## Alur pengguna
Langkah demi langkah dari sisi pengguna.

## Data & API
Tabel/kolom baru, endpoint baru (metode, path, request, respons).

## Edge case
Kondisi tidak biasa dan perilaku yang diharapkan.

## Kriteria selesai
Daftar yang bisa dicek (dan diuji).
```

## Template plan

```markdown
# <Nama fitur>: Implementation Plan

- Spec: `<file spec>`
- Status: Draft | Disetujui | Selesai (<commit/PR>)

## Batasan global
Aturan yang berlaku untuk semua task.

## Task 1: <judul>
- [ ] langkah
- [ ] tes
- [ ] update docs
```
