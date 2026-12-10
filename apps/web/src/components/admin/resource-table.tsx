'use client';
import { useEffect, useState } from 'react';
import Link from 'next/link';
import { adminFetch, AdminApiError, CONFLICT_MESSAGE, fetchList, revalidateSite } from '@/lib/admin-api';
import type { AdminField, AdminMeta, AdminResource } from '@/types/admin';

const SIMPLE = new Set(['text', 'enum', 'bool', 'int', 'date', 'datetime']);

function cell(f: AdminField, v: unknown): string {
  if (v == null || v === '') return '-';
  if (f.kind === 'bool') return v ? 'Ya' : 'Tidak';
  if (f.kind === 'datetime' && typeof v === 'string') return new Date(v).toLocaleString('id-ID');
  return String(v);
}

export function ResourceTable({ schema }: { schema: AdminResource }) {
  const [rows, setRows] = useState<Record<string, unknown>[]>([]);
  const [meta, setMeta] = useState<AdminMeta | null>(null);
  const [page, setPage] = useState(1);
  const [q, setQ] = useState('');
  const [query, setQuery] = useState('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const primary = schema.fields[0];
  const extra = schema.fields.slice(1).filter((f) => SIMPLE.has(f.kind)).slice(0, 3);

  const [tick, setTick] = useState(0);

  useEffect(() => {
    let alive = true;
    fetchList(schema.name, { page, q: query })
      .then((res) => {
        if (!alive) return;
        setRows(res.data);
        setMeta(res.meta);
        setError('');
      })
      .catch((e) => alive && setError(e instanceof Error ? e.message : 'Gagal memuat data'))
      .finally(() => alive && setLoading(false));
    return () => { alive = false; };
  }, [schema.name, page, query, tick]);

  async function remove(row: Record<string, unknown>) {
    const name = String(row[primary.name] ?? `#${row.id}`);
    if (!window.confirm(`Hapus "${name}"?`)) return;
    setError('');
    try {
      await adminFetch(`/api/admin/${schema.name}/${row.id}`, { method: 'DELETE' });
      await revalidateSite();
      setTick((t) => t + 1);
    } catch (e) {
      setError(e instanceof AdminApiError && e.status === 409 ? CONFLICT_MESSAGE : e instanceof Error ? e.message : 'Gagal menghapus');
    }
  }

  const totalPages = meta ? Math.max(1, Math.ceil(meta.total / meta.per_page)) : 1;

  return (
    <div>
      <div className="d-flex justify-content-between align-items-center mb-3 flex-wrap gap-2">
        <h2 className="h4 m-0">{schema.label}</h2>
        <Link className="tp-btn" href={`/admin/${schema.name}/new`}>Tambah {schema.label}</Link>
      </div>
      <form className="d-flex gap-2 mb-3" role="search" onSubmit={(e) => { e.preventDefault(); setPage(1); setQuery(q); }}>
        <input type="search" className="form-control" placeholder="Cari..." aria-label="Cari" value={q} onChange={(e) => setQ(e.target.value)} />
        <button type="submit" className="btn btn-outline-secondary">Cari</button>
      </form>
      {error && <div className="alert alert-danger" role="alert">{error}</div>}
      <div className="table-responsive">
        <table className="table align-middle">
          <thead>
            <tr>
              <th>{primary.label}</th>
              {extra.map((f) => <th key={f.name}>{f.label}</th>)}
              <th style={{ width: 150 }}>Aksi</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((row) => (
              <tr key={String(row.id)}>
                <td><Link href={`/admin/${schema.name}/${row.id}`}>{cell(primary, row[primary.name])}</Link></td>
                {extra.map((f) => <td key={f.name}>{cell(f, row[f.name])}</td>)}
                <td>
                  <Link className="btn btn-sm btn-outline-primary me-1" href={`/admin/${schema.name}/${row.id}`}>Ubah</Link>
                  <button type="button" className="btn btn-sm btn-outline-danger" onClick={() => remove(row)}>Hapus</button>
                </td>
              </tr>
            ))}
            {!loading && rows.length === 0 && (
              <tr><td colSpan={extra.length + 2} className="text-center text-muted">Belum ada data</td></tr>
            )}
          </tbody>
        </table>
      </div>
      {meta && totalPages > 1 && (
        <nav className="d-flex gap-2 align-items-center" aria-label="Halaman">
          <button type="button" className="btn btn-sm btn-outline-secondary" disabled={page <= 1} onClick={() => setPage(page - 1)}>Sebelumnya</button>
          <span>Halaman {page} dari {totalPages} ({meta.total} data)</span>
          <button type="button" className="btn btn-sm btn-outline-secondary" disabled={page >= totalPages} onClick={() => setPage(page + 1)}>Berikutnya</button>
        </nav>
      )}
    </div>
  );
}
