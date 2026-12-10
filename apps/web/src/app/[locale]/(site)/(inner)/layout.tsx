import SiteShell from "@/components/site/site-shell";

// Header/footer data is cached by apiGet; also refresh the prerendered shell.
export const revalidate = 60;

export default function Layout({
  children,
  params,
}: {
  children: React.ReactNode;
  params: Promise<{ locale: string }>;
}) {
  return (
    <SiteShell params={params} variant="inner">
      {children}
    </SiteShell>
  );
}
