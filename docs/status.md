# Status: APRI Platform

Checkpoint kerja tim. **Wajib diperbarui di akhir setiap sesi** (manusia maupun AI), di PR yang sama dengan kodenya.

Terakhir diperbarui: 2026-12-11.

## Fase sekarang

**Fase 1 (Profil + fondasi): kode selesai**, di-merge ke `main` (commit `a69dc0e`, branch `feat/fase-1-profil`).
Cutover dari Laravel: **belum dikonfirmasi** (Q-001).

Berikutnya: **Fase 2 (Akun + E-Learning + Midtrans)** (butuh spec + plan baru).

## Tugas

| # | Tugas | Pemilik | Branch | Status | Catatan |
|---|---|---|---|---|---|
| 1 | Fase 1: profil + fondasi | asyaress | `feat/fase-1-profil` | Selesai | Plan: `specs/2026-12-10-fase-1-profil-fondasi-plan.md` |
| 2 | Cutover Laravel → stack baru | ? | - | Belum mulai / ? | Runbook: `cutover-fase-1.md` |
| 3 | Rapikan dokumentasi (struktur docs baru) | Nabil | `docs/struktur-baru` | Review | PR dari fork `orkvacy/apri-new` |
| 4 | Spec + plan Fase 2 | ? | - | Belum mulai | Lihat Q-002, Q-003 |

Status yang dipakai: `Belum mulai`, `Sedang dikerjakan`, `Review`, `Selesai`, `Tertahan` (tulis alasannya).

## Langkah berikutnya

1. Pastikan status cutover (Q-001), lalu perbarui tugas #2.
2. Lengkapi kebutuhan dari APRI untuk Fase 2 (Q-002).
3. Tulis spec + plan Fase 2 di `docs/specs/`.

## Log handoff

Tulis terbaru di atas. Format: tanggal – nama: apa yang selesai, apa yang menggantung, peringatan untuk sesi berikutnya.

- 2026-12-11 – Nabil: struktur dokumentasi baru ditambahkan (CLAUDE.md, docs/*). Spec dan plan dipindah ke
  `docs/specs/`. Status cutover perlu dikonfirmasi.
- 2026-12-10 – asyaress: Fase 1 di-merge ke `main`.
