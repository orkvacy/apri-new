import { notFound } from 'next/navigation';
import { ResourceForm } from '@/components/admin/resource-form';
import { getResource } from '@/lib/admin-server';

export default async function ResourceNewPage({ params }: { params: Promise<{ resource: string }> }) {
  const { resource } = await params;
  const schema = await getResource(resource);
  if (!schema) notFound();
  return (
    <div>
      <h2 className="h4 mb-3">Tambah {schema.label}</h2>
      <ResourceForm schema={schema} />
    </div>
  );
}
