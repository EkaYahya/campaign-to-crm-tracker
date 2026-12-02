import type { Metadata } from "next";
import "./globals.css";
export const metadata: Metadata = { title: "Kopi Reka — Konsultasi Kemitraan", description: "Konsultasi kemitraan Kopi Reka. Proyek demo Campaign-to-CRM Tracker." };
export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return <html lang="id"><body className="font-sans antialiased">{children}</body></html>;
}
