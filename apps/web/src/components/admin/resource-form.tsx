'use client';
import { useMemo, useState } from 'react';
import { useRouter } from 'next/navigation';
import { adminFetch, AdminApiError, CONFLICT_MESSAGE, revalidateSite, ValidationError } from '@/lib/admin-api';
import type { AdminField, AdminResource } from '@/types/admin';
import { FieldInput, type FieldValue } from './field-input';
import { LocaleTabs } from './locale-tabs';
import { useHydrated } from '@/lib/use-hydrated';

type Values = Record<string, FieldValue>;

const pad = (n: number) => String(n).padStart(2, '0');
export function toLocalInput(iso: unknown): string {
  if (typeof iso !== 'string' || !iso) return '';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '';
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function initial(f: AdminField, raw: unknown, isNew: boolean): FieldValue {
  const v = isNew && raw === undefined ? f.default : raw;
  switch (f.kind) {
    case 'bool': return v === true || v === 1;
    case 'int': return v == null ? '' : String(v);
    case 'list': return Array.isArray(v) ? (v as string[]) : [];
    case 'refs': return Array.isArray(v) ? (v as number[]) : [];
    case 'ref': return typeof v === 'number' ? v : null;
    case 'datetime': return toLocalInput(v);
    case 'date': return typeof v === 'string' ? v.slice(0, 10) : '';
    default: return v == null ? '' : String(v);
  }
}

function toPayload(f: AdminField, v: FieldValue, isNew: boolean): { skip: boolean; value?: unknown } {
  switch (f.kind) {
    case 'int':
      if (v === '' || v == null) return isNew ? { skip: true } : { skip: false, value: null };
      return { skip: false, value: Number(v) };
    case 'datetime':
      if (!v) return { skip: false, value: null };
      return { skip: false, value: new Date(String(v)).toISOString() };
    case 'ref':
      return { skip: false, value: v };
    default:
      return { skip: false, value: v };
  }
}

export function ResourceForm({ schema, value }: { schema: AdminResource; value?: Record<string, unknown> }) {
  const router = useRouter();
  const isNew = !value;
  const itemId = value && typeof value.id === 'number' ? value.id : undefined;

  const keys = useMemo(() => {
    const ks: { field: AdminField; key: string }[] = [];
    for (const f of schema.fields) {
      ks.push({ field: f, key: f.name });
      if (f.translatable) ks.push({ field: f, key: `${f.name}_en` });
    }
    return ks;
  }, [schema]);

  const start = useMemo(() => {
    const o: Values = {};
    for (const { field, key } of keys) o[key] = initial(field, value?.[key], isNew);
    o.slug = value?.slug == null ? '' : String(value.slug);
    return o;
  }, [keys, value, isNew]);

  const [values, setValues] = useState<Values>(start);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState('');
  const [busy, setBusy] = useState(false);
  const hydrated = useHydrated();

  const set = (key: string, v: FieldValue) => setValues((s) => ({ ...s, [key]: v }));

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setErrors({});
    setFormError('');
    const body: Record<string, unknown> = {};
    for (const { field, key } of keys) {
      if (!isNew && JSON.stringify(values[key]) === JSON.stringify(start[key])) continue; // PUT is partial
      const p = toPayload(field, values[key], isNew);
      if (!p.skip) body[key] = p.value;
    }
    if (schema.has_slug && (values.slug !== start.slug) && (!isNew || values.slug)) body.slug = values.slug;
    try {
      if (isNew) await adminFetch(`/api/admin/${schema.name}`, { method: 'POST', json: body });
      else if (Object.keys(body).length > 0) await adminFetch(`/api/admin/${schema.name}/${itemId}`, { method: 'PUT', json: body });
      await revalidateSite();
      router.push(`/admin/${schema.name}`);
      router.refresh();
    } catch (err) {
      if (err instanceof ValidationError) {
        setErrors(err.fields);
        setFormError('Periksa kembali isian yang bertanda galat.');
      } else if (err instanceof AdminApiError) {
        setFormError(err.status === 409 ? `${CONFLICT_MESSAGE} atau nilai sudah ada` : err.message);
      } else {
        setFormError('Terjadi kesalahan, coba lagi');
      }
      setBusy(false);
    }
  }

  return (
    <form onSubmit={submit} noValidate data-resource-form={schema.name}>
      {formError && <div className="alert alert-danger" role="alert">{formError}</div>}
      {schema.fields.map((f) => {
        const en = `${f.name}_en`;
        const mark = f.required ? ' *' : '';
        const labelFor = `f-${f.name}`;
        return (
          <div className="mb-3" data-field={f.name} key={f.name}>
            {f.kind !== 'bool' && <label htmlFor={labelFor} className="form-label fw-semibold">{f.label}{mark}</label>}
            {f.translatable ? (
              <LocaleTabs
                id={f.name}
                idError={!!errors[f.name]}
                enError={!!errors[en]}
                idPane={<FieldInput field={f} name={f.name} value={values[f.name]} onChange={(v) => set(f.name, v)} error={errors[f.name]} />}
                enPane={<FieldInput field={{ ...f, required: false }} name={en} value={values[en]} onChange={(v) => set(en, v)} error={errors[en]} />}
              />
            ) : (
              <FieldInput field={f} name={f.name} value={values[f.name]} onChange={(v) => set(f.name, v)} error={errors[f.name]} excludeId={itemId} />
            )}
            {schema.name !== 'settings' && f.name === 'published_at' && (
              <div className="form-text" data-hint="published_at">Kosongkan untuk terbit sekarang</div>
            )}
          </div>
        );
      })}
      {schema.has_slug && (
        <div className="mb-3" data-field="slug">
          <label htmlFor="f-slug" className="form-label fw-semibold">Slug</label>
          <input id="f-slug" name="slug" className={`form-control ${errors.slug ? 'is-invalid' : ''}`} placeholder="Otomatis dari judul/nama jika kosong"
            value={String(values.slug ?? '')} onChange={(e) => set('slug', e.target.value)} />
          {errors.slug && <div className="invalid-feedback d-block" data-error="slug">{errors.slug}</div>}
        </div>
      )}
      <div className="d-flex gap-2">
        <button type="submit" className="tp-btn" disabled={busy || !hydrated}>Simpan</button>
        <button type="button" className="tp-btn tp-btn-border" onClick={() => router.push(`/admin/${schema.name}`)}>Batal</button>
      </div>
    </form>
  );
}
