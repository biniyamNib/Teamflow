import type { Metadata } from "next";
import { Outfit } from "next/font/google";
import "./globals.css";
import cn from "@/lib/utils";
import { Toaster } from "sonner";
import AuthProvider from "@/features/auth/providers/auth-provider";
import QueryProvider from "@/providers/query-provider";

const outfit = Outfit({
  variable: "--font-outfit",
  subsets: ["latin"],
});

export const metadata: Metadata = {
  title: {
    default: "Team Flow",
    template: "%s | Team Flow",
  },
  description:
    "A modern SaaS application for managing projects, tasks, team members, deadlines, and productivity.",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="en" className={cn("h-full", "antialiased", outfit.variable)}>
      <body className="min-h-full flex flex-col">
        <QueryProvider>
          <AuthProvider>
            {children}
            <Toaster position="top-right" richColors /> 
          </AuthProvider>
        </QueryProvider>
      </body>
    </html>
  );
}
