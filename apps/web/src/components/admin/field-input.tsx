'use client';
import { useState } from 'react';
import type { AdminField } from '@/types/admin';
import { MediaInput } from './media-input';
import { RefSelect } from './ref-select';
import { RichText } from './rich-text';

export type FieldValue = string | number | boolean | string[] | number[] | null;

/** Control for one field (or its `<name>_en` twin) plus its inline error. `name` is the form/error key. */
export function FieldInput({ field, name, value, onChange, error, excludeId }: {
  field: Pick<AdminField, 'kind' | 'options' | 'ref' | 'required' | 'label'>;
  name: string;
  value: FieldValue;
  onChange: (v: FieldValue) => void;
  error?: string;
  excludeId?: number;
}) {
  const id = `f-${name}`;
  const str = typeof value === 'string' ? value : value == null ? '' : String(value);
  const cls = `form-control ${error ? 'is-invalid' : ''}`;
  let control: React.ReactNode;

  switch (field.kind) {
    case 'text':
    case 'url':
    case 'email':
      control = (
        <input id={id} name={name} className={cls} value={str}
          type={field.kind === 'url' ? 'url' : field.kind === 'email' ? 'email' : 'text'}
          onChange={(e) => onChange(e.target.value)} />
      );
      break;
    case 'textarea':
      control = <textarea id={id} name={name} className={cls} rows={5} value={str} onChange={(e) => onChange(e.target.value)} />;
      break;
    case 'html':
      control = <RichText name={name} value={str} onChange={onChange} />;
      break;
    case 'int':
      control = <input id={id} name={name} className={cls} type="number" step={1} value={str} onChange={(e) => onChange(e.target.value)} />;
      break;
    case 'bool':
      control = (
        <div className="form-check form-switch">
          <input id={id} name={name} className="form-check-input" type="checkbox" role="switch" checked={value === true}
            onChange={(e) => onChange(e.target.checked)} />
          <label className="form-check-label" htmlFor={id}>{field.label}</label>
        </div>
      );
      break;
    case 'list':
      control = <ListInput id={id} name={name} value={Array.isArray(value) ? (value as string[]) : []} onChange={onChange} />;
      break;
    case 'file':
      control = <MediaInput name={name} value={str || null} onChange={onChange} />;
      break;
    case 'date':
      control = <input id={id} name={name} className={cls} type="date" value={str} onChange={(e) => onChange(e.target.value)} />;
      break;
    case 'datetime':
      control = <input id={id} name={name} className={cls} type="datetime-local" value={str} onChange={(e) => onChange(e.target.value)} />;
      break;
    case 'enum':
      control = (
        <select id={id} name={name} className={`form-select ${error ? 'is-invalid' : ''}`} value={str} onChange={(e) => onChange(e.target.value)}>
          {!field.required && <option value="">-- Pilih --</option>}
          {(field.options ?? []).map((o) => <option key={o} value={o}>{o}</option>)}
        </select>
      );
      break;
    case 'ref':
      control = <RefSelect name={name} refName={field.ref ?? ''} value={typeof value === 'number' ? value : null} onChange={(v) => onChange(v as number | null)} excludeId={excludeId} />;
      break;
    case 'refs':
      control = <RefSelect name={name} refName={field.ref ?? ''} multiple value={Array.isArray(value) ? (value as number[]) : []} onChange={(v) => onChange((v as number[]) ?? [])} />;
      break;
    default:
      control = null;
  }

  return (
    <>
      {control}
      {error && <div className="invalid-feedback d-block" data-error={name}>{error}</div>}
    </>
  );
}

function ListInput({ id, name, value, onChange }: { id: string; name: string; value: string[]; onChange: (v: string[]) => void }) {
  const [draft, setDraft] = useState('');
  function add() {
    const v = draft.trim();
    if (v && !value.includes(v)) onChange([...value, v]);
    setDraft('');
  }
  return (
    <div data-list={name}>
      <div className="mb-1">
        {value.map((v) => (
          <span key={v} className="badge bg-secondary me-1">
            {v}{' '}
            <button type="button" className="btn-close btn-close-white" style={{ fontSize: 8 }} aria-label={`Hapus ${v}`} onClick={() => onChange(value.filter((x) => x !== v))} />
          </span>
        ))}
      </div>
      <input id={id} className="form-control" placeholder="Ketik lalu tekan Enter" value={draft}
        onChange={(e) => setDraft(e.target.value)}
        onKeyDown={(e) => { if (e.key === 'Enter' || e.key === ',') { e.preventDefault(); add(); } }}
        onBlur={add} />
    </div>
  );
}
