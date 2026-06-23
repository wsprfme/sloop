import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Manages — VPS Control Panel",
  description: "Manage your VPS servers with terminal, files, metrics, and more",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="id">
      <body className="antialiased">{children}</body>
    </html>
  );
}