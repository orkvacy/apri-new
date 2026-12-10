'use client';
import { useMemo, useState } from 'react';
import { adminFetch, AdminApiError, revalidateSite, ValidationError } from '@/lib/admin-api';
import { settingsFields, SOCIAL_KEYS } from '@/lib/admin-settings-schema';
import { FieldInput, type FieldValue } from './field-input';
import { LocaleTabs } from './locale-tabs';
import { useHydrated } from '@/lib/use-hydrated';

type Social = Record<string, string>;

export function SettingsForm({ value }: { value: Record<string, unknown> }) {
  const start = useMemo(() => {
    const o: Record<string, string> = {};
    for (const f of settingsFields) {
      o[f.name] = value[f.name] == null ? '' : String(value[f.name]);
      if (f.translatable) o[`${f.name}_en`] = value[`${f.name}_en`] == null ? '' : String(value[`${f.name}_en`]);
    }
    return o;
  }, [value]);
  const startSocial = useMemo<Social>(() => {
    const raw = (value.social_links ?? {}) as Record<string, unknown>;
    const o: Social = {};
    for (const k of SOCIAL_KEYS) o[k] = typeof raw[k] === 'string' ? (raw[k] as string) : '';
    return o;
  }, [value]);

  const [values, setValues] = useState(start);
  const [social, setSocial] = useState(startSocial);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  const [busy, setBusy] = useState(false);
  const hydrated = useHydrated();

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setErrors({});
    setMsg(null);
    const body: Record<string, unknown> = {};
    for (const k of Object.keys(start)) if (values[k] !== start[k]) body[k] = values[k];
    if (JSON.stringify(social) !== JSON.stringify(startSocial)) {
      const links: Social = {};
      for (const k of SOCIAL_KEYS) if (social[k].trim()) links[k] = social[k].trim();
      body.social_links = links;
    }
    try {
      if (Object.keys(body).length > 0) await adminFetch('/api/admin/settings', { method: 'PUT', json: body });
      await revalidateSite();
      setMsg({ ok: true, text: 'Pengaturan disimpan' });
    } catch (err) {
      if (err instanceof ValidationError) {
        setErrors(err.fields);
        setMsg({ ok: false, text: 'Periksa kembali isian yang bertanda galat.' });
      } else {
        setMsg({ ok: false, text: err instanceof AdminApiError ? err.message : 'Terjadi kesalahan, coba lagi' });
      }
    } finally {
      setBusy(false);
    }
  }

  const set = (k: string, v: FieldValue) => setValues((s) => ({ ...s, [k]: v == null ? '' : String(v) }));

  return (
    <form onSubmit={submit} noValidate>
      {msg && <div className={`alert ${msg.ok ? 'alert-success' : 'alert-danger'}`} role={msg.ok ? 'status' : 'alert'}>{msg.text}</div>}
      {settingsFields.map((f) => {
        const en = `${f.name}_en`;
        return (
          <div className="mb-3" data-field={f.name} key={f.name}>
            <label htmlFor={`f-${f.name}`} className="form-label fw-semibold">{f.label}{f.required ? ' *' : ''}</label>
            {f.translatable ? (
              <LocaleTabs
                id={f.name}
                idError={!!errors[f.name]}
                enError={!!errors[en]}
                idPane={<FieldInput field={f} name={f.name} value={values[f.name]} onChange={(v) => set(f.name, v)} error={errors[f.name]} />}
                enPane={<FieldInput field={f} name={en} value={values[en]} onChange={(v) => set(en, v)} error={errors[en]} />}
              />
            ) : (
              <FieldInput field={f} name={f.name} value={values[f.name]} onChange={(v) => set(f.name, v)} error={errors[f.name]} />
            )}
          </div>
        );
      })}
      <fieldset className="mb-3" data-field="social_links">
        <legend className="fs-6 fw-semibold">Media Sosial</legend>
        {SOCIAL_KEYS.map((k) => (
          <div className="row mb-1" key={k}>
            <label htmlFor={`social-${k}`} className="col-sm-3 col-form-label text-capitalize">{k}</label>
            <div className="col-sm-9">
              <input id={`social-${k}`} name={`social_${k}`} className="form-control" placeholder="https://" value={social[k]}
                onChange={(e) => setSocial((s) => ({ ...s, [k]: e.target.value }))} />
            </div>
          </div>
        ))}
        {errors.social_links && <div className="invalid-feedback d-block" data-error="social_links">{errors.social_links}</div>}
      </fieldset>
      <button type="submit" className="tp-btn" disabled={busy || !hydrated}>Simpan</button>
    </form>
  );
}
