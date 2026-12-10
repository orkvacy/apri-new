'use client';
import { useId, useState } from 'react';

/** Two panes (Indonesia required, English optional). Both stay mounted so the form always holds both values. */
export function LocaleTabs({ id, idPane, enPane, idError, enError }: {
  id: string;
  idPane: React.ReactNode;
  enPane: React.ReactNode;
  idError?: boolean;
  enError?: boolean;
}) {
  const uid = useId();
  const [active, setActive] = useState<'id' | 'en'>('id');
  const tab = (key: 'id' | 'en', label: string, err?: boolean) => (
    <button
      type="button"
      role="tab"
      id={`${uid}-${key}`}
      aria-selected={active === key}
      aria-controls={`${uid}-${key}-panel`}
      className={`nav-link ${active === key ? 'active' : ''} ${err ? 'text-danger' : ''}`}
      onClick={() => setActive(key)}
    >
      {label}{err ? ' *' : ''}
    </button>
  );
  return (
    <div data-locale-tabs={id}>
      <div className="nav nav-tabs mb-2" role="tablist">
        {tab('id', 'Indonesia', idError)}
        {tab('en', 'English', enError)}
      </div>
      <div role="tabpanel" id={`${uid}-id-panel`} aria-labelledby={`${uid}-id`} hidden={active !== 'id'}>{idPane}</div>
      <div role="tabpanel" id={`${uid}-en-panel`} aria-labelledby={`${uid}-en`} hidden={active !== 'en'}>{enPane}</div>
    </div>
  );
}
