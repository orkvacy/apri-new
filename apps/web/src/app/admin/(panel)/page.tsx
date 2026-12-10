import Link from 'next/link';
import { serverApi } from '@/lib/admin-server';

type Msg = { id: number; name: string; subject: string; is_read: boolean; created_at: string };

const STAT_LABELS: [string, string, string][] = [
  ['journals', 'Jurnal', '/admin/journals'],
  ['members', 'Anggota', '/admin/members'],
  ['collaborations', 'Kerja Sama', '/admin/collaborations'],
  ['researches', 'Penelitian', '/admin/researches'],
  ['activities', 'Aktivitas', '/admin/activities'],
];

export default async function AdminHome() {
  let stats: Record<string, number> = {};
  let messages: Msg[] = [];
  try {
    const s = await serverApi('/api/public/stats');
    if (s.ok) stats = ((await s.json()) as { data: Record<string, number> }).data;
    const m = await serverApi('/api/admin/contact-messages?per_page=5');
    if (m.ok) messages = ((await m.json()) as { data: Msg[] }).data;
  } catch {
    /* show an empty dashboard */
  }
  return (
    <div>
      <h2 className="h4 mb-3">Ringkasan</h2>
      <div className="row g-3 mb-4">
        {STAT_LABELS.map(([key, label, href]) => (
          <div className="col-6 col-md-4" key={key}>
            <Link href={href} className="d-block p-3 border rounded text-center">
              <div className="h3 m-0">{stats[key] ?? 0}</div>
              <div>{label}</div>
            </Link>
          </div>
        ))}
      </div>
      <h3 className="h5">Pesan kontak terbaru</h3>
      {messages.length === 0 ? (
        <p className="text-muted">Belum ada pesan.</p>
      ) : (
        <ul className="list-group">
          {messages.map((m) => (
            <li className="list-group-item" key={m.id}>
              <strong>{m.name}</strong>: {m.subject} {!m.is_read && <span className="badge bg-primary">Baru</span>}
            </li>
          ))}
        </ul>
      )}
      <p className="mt-2"><Link href="/admin/contact-messages">Lihat semua pesan</Link></p>
    </div>
  );
}
