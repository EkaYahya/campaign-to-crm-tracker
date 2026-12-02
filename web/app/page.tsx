import Link from "next/link";
import LeadForm from "./lead-form";

export default function Home() {
 return <main>
  <section className="bg-forest text-white gridpaper min-h-[720px]">
   <div className="mx-auto max-w-7xl px-5 sm:px-8">
    <header className="flex items-center justify-between py-7 border-b border-white/20">
     <Link href="/" className="flex items-center gap-3 font-bold tracking-tight text-xl"><span className="flex h-10 w-10 items-center justify-center rounded-xl bg-lime text-ink text-lg">K.</span>Kopi Reka<span className="text-lime">/</span></Link>
     <Link href="/dashboard" className="text-xs sm:text-sm rounded-full border border-white/30 px-4 py-2 hover:bg-white/10">Masuk dashboard ↗</Link>
    </header>
    <div className="grid gap-12 lg:grid-cols-[1.15fr_.85fr] items-center py-16 sm:py-24">
     <div>
      <div className="mb-7 inline-flex items-center gap-2 rounded-full bg-white/10 border border-white/20 px-4 py-2 text-xs font-semibold uppercase tracking-[.18em] text-lime"><span className="h-2 w-2 rounded-full bg-lime"/>Peluang kemitraan 2026</div>
      <h1 className="text-5xl sm:text-6xl lg:text-[82px] leading-[1.02] font-bold tracking-[-.055em] max-w-3xl">Bisnis kopi yang <span className="text-lime">tumbuh bersama.</span></h1>
      <p className="mt-7 max-w-xl text-base sm:text-lg leading-relaxed text-white/75">Bangun gerai Kopi Reka di kotamu. Ceritakan rencanamu, lalu tim kemitraan kami akan membantu menghitung langkah berikutnya.</p>
      <div className="mt-10 flex flex-wrap gap-6 text-sm text-white/75"><span>✳ Panduan operasional</span><span>✳ Dukungan pemasaran</span><span>✳ Konsultasi gratis</span></div>
     </div>
     <div id="konsultasi" className="rounded-[30px] bg-cream p-6 sm:p-9 text-ink shadow-soft relative overflow-hidden">
      <div className="absolute right-0 top-0 h-24 w-24 rounded-bl-full bg-lime/50"/>
      <div className="relative"><p className="text-xs font-bold uppercase tracking-[.18em] text-forest/60">Mulai dari sini</p><h2 className="mt-3 text-3xl sm:text-4xl font-bold tracking-tight">Mari ngobrol soal gerai impianmu.</h2><p className="mt-3 text-sm text-ink/65">Isi dua data singkat. Tim kami akan menghubungi melalui WhatsApp.</p><LeadForm /></div>
     </div>
    </div>
   </div>
  </section>
  <section className="mx-auto max-w-7xl px-5 sm:px-8 py-20 sm:py-28">
   <div className="grid lg:grid-cols-[.8fr_1.2fr] gap-12"><div><p className="text-xs uppercase tracking-[.2em] font-bold text-forest/55">Cara kerjanya</p><h2 className="mt-4 text-4xl sm:text-5xl font-bold tracking-tight">Satu langkah kecil untuk mulai.</h2><p className="mt-5 text-ink/65 leading-relaxed">Setiap calon mitra mendapat tindak lanjut yang jelas dari tim kami.</p></div>
    <div className="grid sm:grid-cols-3 gap-4">{[["01","Kirim minat","Isi nama dan nomor WhatsApp."],["02","Kami hubungi","Account Executive membahas kebutuhanmu."],["03","Rancang langkah","Tentukan peluang kerja sama yang cocok."]].map(([n,t,d])=><div key={n} className="rounded-3xl bg-white p-6 border border-ink/10"><span className="text-4xl font-bold text-forest/20">{n}</span><h3 className="mt-10 text-xl font-bold">{t}</h3><p className="mt-3 text-sm leading-relaxed text-ink/60">{d}</p></div>)}</div>
   </div>
  </section>
  <footer className="border-t border-ink/10 px-5 sm:px-8 py-8"><div className="mx-auto max-w-7xl flex flex-col sm:flex-row gap-2 justify-between text-xs text-ink/55"><span>© 2026 Kopi Reka · Brand dan data fiktif untuk portofolio.</span><span>Campaign-to-CRM Tracker</span></div></footer>
 </main>
}
