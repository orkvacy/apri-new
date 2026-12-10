// Root-level fallback (outside any locale). Multiple root layouts exist, so it renders its own html/body.
export default function RootNotFound() {
  return (
    <html lang="id">
      <body style={{ fontFamily: 'sans-serif', textAlign: 'center', padding: '4rem 1rem' }}>
        <h1>404</h1>
        <p>Halaman tidak ditemukan / Page not found.</p>
        <a href="/id">Beranda</a> · <a href="/en">Home</a>
      </body>
    </html>
  );
}
