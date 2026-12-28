import type { Metadata } from "next";
import { Providers } from "@/components/providers";
import { Sidebar } from "@/components/sidebar";
import "./globals.css";

export const metadata: Metadata = {
  title: "NusaClear — Operations Console",
  description: "Interbank transfer simulator, operator trace timeline, and EOD GL reconciliation workbench.",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className="dark">
      <body className="min-h-screen antialiased">
        <Providers>
          <div className="flex min-h-screen flex-col md:flex-row">
            <Sidebar />
            <main className="min-w-0 flex-1 px-5 py-6 md:px-8 md:py-8">{children}</main>
          </div>
        </Providers>
      </body>
    </html>
  );
}
