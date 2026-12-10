'use client';
import { useEffect } from 'react';
import { useRouter } from 'next/navigation';
import { setUnauthorizedHandler } from '@/lib/admin-api';
import { AdminSidebar } from './admin-sidebar';
import type { AdminResource, AdminUser } from '@/types/admin';

// Markup adapted from components/dashboard/dashboard-banner.tsx and dashboard-content-wrapper.tsx.
export function AdminShell({ schema, user, children }: { schema: AdminResource[]; user: AdminUser; children: React.ReactNode }) {
  const router = useRouter();
  useEffect(() => {
    setUnauthorizedHandler(() => router.replace('/admin/login'));
    return () => setUnauthorizedHandler(null);
  }, [router]);

  return (
    <>
      <section className="tp-dashboard-banner-wrap">
        <div className="container">
          <div className="row">
            <div className="col-lg-12">
              <div
                className="tp-dashboard-banner-bg mt-30"
                style={{ backgroundImage: 'url(/assets/img/dashboard/bg/dashboard-bg-1.jpg)' }}
              >
                <div className="tp-instructor-wrap d-flex justify-content-between">
                  <div className="tp-instructor-info d-flex">
                    <div className="tp-instructor-content">
                      <h4 className="tp-instructor-title">Panel Admin APRI</h4>
                      <span>{user.name} ({user.email})</span>
                    </div>
                  </div>
                  <div className="tp-instructor-course-btn">
                    <a className="tp-btn-add-course" href="/id" target="_blank" rel="noopener noreferrer">Lihat situs</a>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>
      <section className="tpd-main pb-75">
        <div className="container">
          <div className="row">
            <div className="col-lg-3">
              <AdminSidebar schema={schema} />
            </div>
            <div className="col-lg-9">
              <div className="tpd-content-layout">{children}</div>
            </div>
          </div>
        </div>
      </section>
    </>
  );
}
