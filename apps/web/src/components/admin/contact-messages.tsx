'use client';
import { useEffect, useState } from 'react';
import { adminFetch } from '@/lib/admin-api';
import type { AdminList } from '@/types/admin';

type Msg = { id: number; name: string; email: string; phone: string | null; subject: string; message: string; is_read: boolean; created_at: string };

export function ContactMessages() {
  const [rows, setRows] = useState<Msg[]>([]);
  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [error, setError] = useState('');

  const [tick, setTick] = useState(0);

  useEffect(() => {
    let alive = true;
    adminFetch<AdminList<Msg>>(`/api/admin/contact-messages?page=${page}&per_page=20`)
      .then((res) => {
        if (!alive) return;
        setRows(res.data);
        setTotalPages(Math.max(1, Math.ceil(res.meta.total / res.meta.per_page)));
        setError('');
      })
      .catch((e) => alive && setError(e instanceof Error ? e.message : 'Gagal memuat pesan'));
    return () => { alive = false; };
  }, [page, tick]);

  async function markRead(id: number) {
    try {
      await adminFetch(`/api/admin/contact-messages/${id}/read`, { method: 'PUT' });
      setTick((t) => t + 1);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal memperbarui pesan');
    }
  }

  return (
    <div>
      <h2 className="h4 mb-3">Pesan Kontak</h2>
      {error && <div className="alert alert-danger" role="alert">{error}</div>}
      {rows.length === 0 && !error && <p className="text-muted">Belum ada pesan.</p>}
      {rows.map((m) => (
        <div className="border rounded p-3 mb-2" key={m.id}>
          <div className="d-flex justify-content-between">
            <strong>{m.subject}</strong>
            <span>{new Date(m.created_at).toLocaleString('id-ID')}</span>
          </div>
          <div className="small text-muted">{m.name} &lt;{m.email}&gt;{m.phone ? ` - ${m.phone}` : ''}</div>
          <p className="mt-2 mb-2" style={{ whiteSpace: 'pre-wrap' }}>{m.message}</p>
          {m.is_read ? (
            <span className="badge bg-secondary">Sudah dibaca</span>
          ) : (
            <button type="button" className="btn btn-sm btn-outline-primary" onClick={() => markRead(m.id)}>Tandai sudah dibaca</button>
          )}
        </div>
      ))}
      {totalPages > 1 && (
        <nav className="d-flex gap-2 align-items-center" aria-label="Halaman">
          <button type="button" className="btn btn-sm btn-outline-secondary" disabled={page <= 1} onClick={() => setPage(page - 1)}>Sebelumnya</button>
          <span>Halaman {page} dari {totalPages}</span>
          <button type="button" className="btn btn-sm btn-outline-secondary" disabled={page >= totalPages} onClick={() => setPage(page + 1)}>Berikutnya</button>
        </nav>
      )}
    </div>
  );
}
