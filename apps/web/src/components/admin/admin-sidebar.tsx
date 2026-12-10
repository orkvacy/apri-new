'use client';
import React from 'react';
import Link from 'next/link';
import { usePathname, useRouter } from 'next/navigation';
import { adminFetch } from '@/lib/admin-api';
import type { AdminResource } from '@/types/admin';

type Item = { title: string; href: string };
type Section = { section: string; items: Item[] };

export function buildMenu(schema: AdminResource[]): Section[] {
  const label = (name: string) => schema.find((r) => r.name === name)?.label;
  const res = (name: string, fallback: string): Item => ({ title: label(name) ?? fallback, href: `/admin/${name}` });
  return [
    { section: 'Beranda', items: [{ title: 'Beranda', href: '/admin' }] },
    { section: 'Berita', items: [res('posts', 'Berita'), res('categories', 'Kategori'), res('tags', 'Tag'), res('authors', 'Penulis')] },
    {
      section: 'Profil',
      items: [res('pages', 'Halaman'), res('members', 'Anggota'), res('collaborations', 'Kerja Sama'), res('researches', 'Penelitian'),
        res('activities', 'Aktivitas'), res('journals', 'Jurnal'), res('faqs', 'FAQ')],
    },
    {
      section: 'Situs',
      items: [{ title: 'Pengaturan', href: '/admin/settings' }, res('menu_items', 'Menu'), res('redirects', 'Redirect')],
    },
    { section: 'Pesan', items: [{ title: 'Pesan Kontak', href: '/admin/contact-messages' }] },
  ];
}

export function AdminSidebar({ schema }: { schema: AdminResource[] }) {
  const pathname = usePathname();
  const router = useRouter();
  const menu = buildMenu(schema);

  const isActive = (href: string) => (href === '/admin' ? pathname === '/admin' : pathname === href || pathname.startsWith(`${href}/`));

  async function logout(e: React.MouseEvent) {
    e.preventDefault();
    try {
      await adminFetch('/api/auth/logout', { method: 'POST' });
    } finally {
      router.replace('/admin/login');
      router.refresh();
    }
  }

  return (
    <div className="tpd-user-sidebar">
      <div className="tp-user-wrap">
        <div className="tp-user-menu">
          <nav>
            <ul>
              {menu.map((s, i) => (
                <React.Fragment key={s.section}>
                  {s.items.length > 1 || i > 0 ? <li className={`tp-user-menu-title ${i !== 0 ? 'space-gap' : ''}`}>{s.section}</li> : null}
                  <ul>
                    {s.items.map((item) => (
                      <li key={item.href}>
                        <Link className={isActive(item.href) ? 'active' : ''} href={item.href}>{item.title}</Link>
                      </li>
                    ))}
                  </ul>
                </React.Fragment>
              ))}
              <li className="tp-user-menu-title space-gap">Akun</li>
              <ul>
                <li><Link href="/admin/login" onClick={logout}>Keluar</Link></li>
              </ul>
            </ul>
          </nav>
        </div>
      </div>
    </div>
  );
}
