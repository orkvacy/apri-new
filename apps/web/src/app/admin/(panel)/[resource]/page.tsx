import { notFound } from 'next/navigation';
import { ResourceTable } from '@/components/admin/resource-table';
import { getResource } from '@/lib/admin-server';

export default async function ResourceListPage({ params }: { params: Promise<{ resource: string }> }) {
  const { resource } = await params;
  const schema = await getResource(resource);
  if (!schema) notFound();
  return <ResourceTable schema={schema} />;
}
