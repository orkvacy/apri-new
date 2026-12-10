"use client";
import { Suspense } from "react";
import { useLocale } from "next-intl";
import { useSearchParams } from "next/navigation";
import { Link, usePathname } from "@/i18n/navigation";
import { routing } from "@/i18n/routing";

const LABELS: Record<string, string> = { id: "ID", en: "EN" };

function Switcher() {
  const current = useLocale();
  const pathname = usePathname(); // without locale prefix
  const qs = useSearchParams().toString();
  const href = qs ? `${pathname}?${qs}` : pathname;
  return <SwitcherLinks current={current} href={href} />;
}

function SwitcherLinks({ current, href }: { current: string; href: string }) {
  return (
    <div className="apri-lang-switcher d-flex align-items-center" style={{ gap: 8 }}>
      {routing.locales.map((l) => (
        <Link
          key={l}
          href={href}
          locale={l}
          aria-current={l === current ? "true" : undefined}
          style={{ fontWeight: l === current ? 700 : 400, opacity: l === current ? 1 : 0.8 }}
        >
          {LABELS[l] ?? l.toUpperCase()}
        </Link>
      ))}
    </div>
  );
}

/** Swaps the locale prefix of the active path, keeping the query string. */
export default function LanguageSwitcher() {
  return (
    <Suspense fallback={<SwitcherLinks current="" href="/" />}>
      <Switcher />
    </Suspense>
  );
}
