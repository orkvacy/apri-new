import { LoginForm } from '@/components/admin/login-form';

export default function AdminLoginPage() {
  return (
    <main className="container pt-100 pb-100" style={{ maxWidth: 480 }}>
      <h1 className="h3 mb-4">Masuk Panel Admin</h1>
      <LoginForm />
    </main>
  );
}
