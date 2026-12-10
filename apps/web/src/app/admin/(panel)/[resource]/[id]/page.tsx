import { notFound } from 'next/navigation';
import { ResourceForm } from '@/components/admin/resource-form';
import { getResource, serverApi } from '@/lib/admin-server';

export default async function ResourceEditPage({ params }: { params: Promise<{ resource: string; id: string }> }) {
  const { resource, id } = await params;
  const schema = await getResource(resource);
  if (!schema || !/^\d+$/.test(id)) notFound();
  const res = await serverApi(`/api/admin/${schema.name}/${id}`);
  if (res.status === 404) notFound();
  if (!res.ok) throw new Error(`item ${res.status}`);
  const item = ((await res.json()) as { data: Record<string, unknown> }).data;
  return (
    <div>
      <h2 className="h4 mb-3">Ubah {schema.label}</h2>
      <ResourceForm key={id} schema={schema} value={item} />
    </div>
  );
}
