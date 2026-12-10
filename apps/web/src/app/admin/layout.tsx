import { Outfit, Jost, Crimson_Pro } from 'next/font/google';
import type { Metadata } from 'next';
import '../globals.scss';

const outfit_bold = Outfit({ subsets: ['latin'], weight: ["300", "400", "500", "600", "700", "800"], variable: '--tp-ff-body' });
const outfit_heading = Outfit({ subsets: ['latin'], weight: ["300", "400", "500", "600", "700", "800"], variable: '--tp-ff-heading' });
const outfit_p = Outfit({ subsets: ['latin'], weight: ["300", "400", "500", "600", "700", "800"], variable: '--tp-ff-p' });
const jost_primary = Jost({ subsets: ['latin'], weight: ["300", "400", "500", "600", "700", "800"], variable: '--tp-ff-primary' });
const crimson_secondary = Crimson_Pro({ subsets: ['latin'], weight: ["300", "400", "500", "600", "700", "800"], variable: '--tp-ff-secondary' });

export const metadata: Metadata = {
  title: 'Panel Admin APRI',
  robots: { index: false, follow: false },
};

// Admin is Indonesian only and has its own root layout (no next-intl).
export default function AdminRootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="id" suppressHydrationWarning>
      <body className={`${outfit_bold.variable} ${outfit_heading.variable} ${outfit_p.variable} ${jost_primary.variable} ${crimson_secondary.variable}`}>
        {children}
      </body>
    </html>
  );
}
