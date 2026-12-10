import { AdminShell } from '@/components/admin/admin-shell';
import { getSchema, requireAdmin } from '@/lib/admin-server';

export const dynamic = 'force-dynamic';

export default async function PanelLayout({ children }: { children: React.ReactNode }) {
  const user = await requireAdmin();
  const schema = await getSchema();
  return <AdminShell schema={schema} user={user}>{children}</AdminShell>;
}
