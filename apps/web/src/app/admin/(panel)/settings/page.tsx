import { SettingsForm } from '@/components/admin/settings-form';
import { serverApi } from '@/lib/admin-server';

export default async function SettingsPage() {
  const res = await serverApi('/api/admin/settings');
  if (!res.ok) throw new Error(`settings ${res.status}`);
  const data = ((await res.json()) as { data: Record<string, unknown> }).data;
  return (
    <div>
      <h2 className="h4 mb-3">Pengaturan Situs</h2>
      <SettingsForm value={data} />
    </div>
  );
}
