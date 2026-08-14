import type { Metadata } from "next";
import "./globals.css";
import { Topbar } from "@/components/Topbar";

export const metadata: Metadata = {
  title: "Compliance Copilot — AI Regulatory Intelligence",
  description:
    "AI-powered regulatory compliance platform for Indian financial services. Automated monitoring, risk assessment, gap analysis, and stakeholder reporting across RBI and SEBI publications.",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <head>
        <link rel="preconnect" href="https://fonts.googleapis.com" />
        <link rel="preconnect" href="https://fonts.gstatic.com" crossOrigin="anonymous" />
        <link
          href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&display=swap"
          rel="stylesheet"
        />
      </head>
      <body className="min-h-screen overflow-x-hidden">
        <Topbar />
        <div className="mx-auto min-h-screen max-w-[92rem] px-4 pb-10 pt-4 sm:px-6 lg:px-8">
          <main className="pt-28 sm:pt-32">{children}</main>
        </div>
      </body>
    </html>
  );
}
