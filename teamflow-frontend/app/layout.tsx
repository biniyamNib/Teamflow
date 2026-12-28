import type { Metadata } from "next";
import { Outfit } from "next/font/google";
import "./globals.css";
import cn from "@/lib/utils";
import AuthProvider from "@/features/auth/providers/auth-provider";

const outfit = Outfit({
  variable: "--font-outfit",
  subsets: ["latin"],
});

export const metadata: Metadata = {
  title: { 
    default: "Team Flow",
    template: "%s | Team Flow" 
  },
  description: "A modern SaaS application for managing projects, tasks, team members, deadlines, and productivity.",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html
      lang="en"
      className={cn('h-full', 'antialiased', outfit.variable )}
    >
      <body className="min-h-full flex flex-col">
        <AuthProvider>
          {children}
        </AuthProvider>
      </body>
    </html>
  );
}
