'use client';
import { useState } from 'react';
import { useRouter } from 'next/navigation';
import { adminFetch, AdminApiError } from '@/lib/admin-api';
import { useHydrated } from '@/lib/use-hydrated';

export function LoginForm() {
  const router = useRouter();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const hydrated = useHydrated();

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError('');
    try {
      await adminFetch('/api/auth/login', { method: 'POST', json: { email, password } });
      router.replace('/admin');
      router.refresh();
    } catch (err) {
      if (err instanceof AdminApiError && err.status === 401) setError('Email atau password salah');
      else if (err instanceof AdminApiError && err.status === 429) setError('Terlalu banyak percobaan, coba lagi sebentar lagi');
      else setError('Terjadi kesalahan, coba lagi');
      setBusy(false);
    }
  }

  return (
    <form onSubmit={submit} noValidate>
      {error && <div className="alert alert-danger" role="alert">{error}</div>}
      <div className="mb-3">
        <label htmlFor="login-email" className="form-label">Email</label>
        <input id="login-email" type="email" className="form-control" autoComplete="username" value={email} onChange={(e) => setEmail(e.target.value)} />
      </div>
      <div className="mb-3">
        <label htmlFor="login-password" className="form-label">Password</label>
        <input id="login-password" type="password" className="form-control" autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} />
      </div>
      <button type="submit" className="tp-btn" disabled={busy || !hydrated}>Masuk</button>
    </form>
  );
}
