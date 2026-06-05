export default function Home() {
  const apiBase =
    process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080/v1";

  return (
    <main className="mx-auto flex min-h-screen max-w-3xl flex-col justify-center gap-6 px-6 py-12">
      <header>
        <p className="text-sm uppercase tracking-widest text-slate-500">
          {process.env.NEXT_PUBLIC_APP_NAME ?? "OcrFlow"}
        </p>
        <h1 className="mt-2 text-4xl font-bold">OCR API Platform</h1>
        <p className="mt-3 text-slate-600 dark:text-slate-400">
          Layanan OCR berbasis Tesseract dengan API key, custom JSON response,
          dan riwayat pemrosesan.
        </p>
      </header>

      <section className="rounded-lg border border-slate-200 p-5 dark:border-slate-800">
        <h2 className="font-semibold">Skeleton aktif</h2>
        <ul className="mt-2 list-disc pl-5 text-sm text-slate-600 dark:text-slate-400">
          <li>Frontend: Next.js (App Router) + Tailwind</li>
          <li>Backend: Go (chi-style mux), endpoint health & version</li>
          <li>OCR engine: Tesseract (eng + ind) di image backend</li>
          <li>API base: <code>{apiBase}</code></li>
        </ul>
      </section>

      <section className="rounded-lg border border-dashed border-slate-300 p-5 text-sm dark:border-slate-700">
        Halaman ini akan diganti dengan landing + dashboard sesuai PRD §17.
        Lihat <code>docs/PRD.md</code> untuk roadmap lengkap.
      </section>
    </main>
  );
}
