'use client';
import { useId, useState } from 'react';
import { adminFetch, AdminApiError } from '@/lib/admin-api';
import { mediaUrl } from '@/lib/media';

export type UploadResult = { url: string; path: string; mime: string; size: number };

export async function uploadMedia(file: File): Promise<UploadResult> {
  const fd = new FormData();
  fd.append('file', file);
  const res = await adminFetch<{ data: UploadResult }>('/api/admin/media', { method: 'POST', body: fd });
  return res.data;
}

const isImage = (u: string) => /\.(png|jpe?g|gif|webp|svg|avif)(\?.*)?$/i.test(u);

export function MediaInput({ name, value, onChange, accept }: {
  name?: string;
  value: string | null;
  onChange: (url: string | null) => void;
  accept?: string;
}) {
  const uid = useId();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const url = mediaUrl(value);

  async function pick(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    e.target.value = '';
    if (!file) return;
    setBusy(true);
    setError('');
    try {
      onChange((await uploadMedia(file)).url);
    } catch (err) {
      setError(err instanceof AdminApiError ? err.message : 'Gagal mengunggah berkas');
    } finally {
      setBusy(false);
    }
  }

  return (
    <div>
      {value && (
        <div className="mb-2">
          {url && isImage(url) ? (
            // eslint-disable-next-line @next/next/no-img-element
            <img src={url} alt="Pratinjau" style={{ maxWidth: 200, maxHeight: 140, objectFit: 'contain', border: '1px solid #ddd' }} />
          ) : url ? (
            <a href={url} target="_blank" rel="noopener noreferrer">{value}</a>
          ) : (
            <span className="text-muted">{value}</span>
          )}
          <button type="button" className="btn btn-sm btn-link text-danger" onClick={() => onChange(null)}>Hapus</button>
        </div>
      )}
      <input
        id={uid}
        type="file"
        className="form-control"
        accept={accept}
        disabled={busy}
        onChange={pick}
        aria-label={name ? `Unggah ${name}` : 'Unggah berkas'}
      />
      {name && <input type="hidden" name={name} value={value ?? ''} readOnly />}
      {busy && <div className="small text-muted">Mengunggah...</div>}
      {error && <div className="small text-danger" role="alert">{error}</div>}
    </div>
  );
}
