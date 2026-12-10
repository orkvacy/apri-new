'use client';
import { useEffect, useState } from 'react';
import { fetchList, itemLabel } from '@/lib/admin-api';

type Opt = { id: number; label: string };

export function RefSelect({ name, refName, multiple, value, onChange, excludeId }: {
  name: string;
  refName: string;
  multiple?: boolean;
  value: number | number[] | null;
  onChange: (v: number | number[] | null) => void;
  excludeId?: number;
}) {
  const [opts, setOpts] = useState<Opt[]>([]);
  const [q, setQ] = useState('');
  const [error, setError] = useState('');
  const [known, setKnown] = useState<Record<number, string>>({});

  useEffect(() => {
    let alive = true;
    const t = setTimeout(async () => {
      try {
        const res = await fetchList(refName, { perPage: 100, q });
        if (!alive) return;
        const list = res.data.map((it) => ({ id: Number(it.id), label: itemLabel(it) }));
        setKnown((k) => ({ ...k, ...Object.fromEntries(list.map((o) => [o.id, o.label])) }));
        setOpts(list);
        setError('');
      } catch {
        if (alive) setError('Gagal memuat pilihan');
      }
    }, q ? 250 : 0);
    return () => {
      alive = false;
      clearTimeout(t);
    };
  }, [refName, q]);

  const selected = multiple ? ((value as number[] | null) ?? []) : value == null ? [] : [value as number];
  // keep already-selected items visible even when the search filters them out
  const shown: Opt[] = [...opts];
  for (const id of selected) if (!shown.some((o) => o.id === id)) shown.push({ id, label: known[id] ?? `#${id}` });
  const visible = shown.filter((o) => o.id !== excludeId);

  const search = (
    <input type="search" className="form-control form-control-sm mb-1" placeholder="Cari..." aria-label={`Cari ${name}`} value={q} onChange={(e) => setQ(e.target.value)} />
  );

  return (
    <div>
      {search}
      {error && <div className="small text-danger">{error}</div>}
      {multiple ? (
        <div style={{ maxHeight: 180, overflowY: 'auto', border: '1px solid #ddd', padding: '6px 10px' }}>
          {visible.length === 0 && <span className="text-muted small">Tidak ada data</span>}
          {visible.map((o) => (
            <div className="form-check" key={o.id}>
              <input
                className="form-check-input"
                type="checkbox"
                id={`${name}-${o.id}`}
                checked={selected.includes(o.id)}
                onChange={(e) => onChange(e.target.checked ? [...selected, o.id] : selected.filter((x) => x !== o.id))}
              />
              <label className="form-check-label" htmlFor={`${name}-${o.id}`}>{o.label}</label>
            </div>
          ))}
        </div>
      ) : (
        <select
          name={name}
          className="form-select"
          value={value == null ? '' : String(value)}
          onChange={(e) => onChange(e.target.value === '' ? null : Number(e.target.value))}
        >
          <option value="">-- Pilih --</option>
          {visible.map((o) => <option key={o.id} value={o.id}>{o.label}</option>)}
        </select>
      )}
    </div>
  );
}
