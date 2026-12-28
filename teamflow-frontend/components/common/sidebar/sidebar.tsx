"use client";

import Link from "next/link";
import {
  LayoutDashboard,
  FolderKanban,
  ListChecks,
  Users,
  Settings,
  LogOut,
  Layers,
} from "lucide-react";
import { usePathname } from "next/navigation";
import type { LucideIcon } from "lucide-react";
import cn from "@/lib/utils";

type NavLinksProps = {
  name: string;
  icon: LucideIcon;
  href: string;
};

type TooltipProps = {
  content: string;
  children: React.ReactNode;
  className?: string;
};

const navLinks: NavLinksProps[] = [
  {
    name: "Dashboard",
    icon: LayoutDashboard,
    href: "/dashboard",
  },
  {
    name: "Projects",
    icon: FolderKanban,
    href: "/projects",
  },
  {
    name: "Tasks",
    icon: ListChecks,
    href: "/tasks",
  },
  {
    name: "Team",
    icon: Users,
    href: "/team",
  },
];

const Tooltip = ({ content, children }: TooltipProps) => {
  return (
    <div className="group relative flex items-center">
      {children}
      <div
        className="absolute left-full ml-3 px-2 py-1.5
          rounded-md bg-gray-900 text-white text-xs font-medium
          whitespace-nowrap
          opacity-0 invisible
          group-hover:opacity-100 group-hover:visible
          transition-all duration-200
          pointer-events-none
          z-50
          md:hidden"
      >
        {content}
        <div className="absolute top-1/2 left-1 -translate-y-1/2 border-4 border-transparent border-r-gray-900" />
      </div>
    </div>
  );
};

const Sidebar = () => {
  const pathname = usePathname();
  const activeLink = navLinks
    .filter(
      (item) => pathname === item.href || pathname.startsWith(`${item.href}/`),
    )
    .sort((a, b) => b.href.length - a.href.length)[0];

  return (
    <aside className="sticky top-0 flex z-20 h-screen w-26 md:w-64 shrink-0 flex-col border-r border-gray-200 bg-white">
      {/* Logo section */}
      <div className="flex h-20 items-center justify-center md:justify-start gap-3 border-b border-gray-100 px-6">
        <Tooltip content="Team Flow">
          <div className="flex size-10 items-center justify-center rounded-xl bg-indigo-600 text-white">
            <Layers size={23} />
          </div>
        </Tooltip>

        <span className="hidden md:block text-xl font-bold tracking-tight text-gray-900">
          TeamFlow
        </span>
      </div>

      {/* Navigation section */}
      <nav className="flex-1 space-y-2 px-4 py-6">
        <p className="hidden md:block mb-4 px-3 text-xs font-semibold uppercase tracking-wider text-gray-400">
          Workspace
        </p>

        {navLinks.map((item) => {
          const isActive = activeLink?.href === item.href;
          const Icon = item.icon;

          return (
            <Tooltip key={item.name} content={item.name}>
              <Link
                href={item.href}
                className={cn(
                  "flex items-center justify-center md:justify-start w-full gap-3 rounded-lg px-3 py-3 text-sm font-medium transition-colors",
                  isActive
                    ? "bg-indigo-50 text-indigo-600"
                    : "text-gray-600 hover:bg-gray-50 hover:text-gray-900",
                )}
              >
                <Icon size={20} />
                <span className="hidden md:inline">{item.name}</span>
              </Link>
            </Tooltip>
          );
        })}
      </nav>

      {/* Bottom section */}
      <div className="border-t border-gray-100 p-4">
        <Tooltip content="Settings">
          <Link
            href="/settings"
            className="flex items-center justify-center md:justify-start gap-3 rounded-lg px-3 py-3 text-sm font-medium text-gray-600 hover:bg-gray-50 w-full"
          >
            <Settings size={20} />
            <span className="hidden md:inline">Settings</span>
          </Link>
        </Tooltip>

        {/* User profile */}
        <div className="mt-4 flex flex-col md:flex-row items-center gap-3 border-t border-gray-100 px-2 pt-4">
          <Tooltip content="Profile">
            <div className="flex size-10 shrink-0 items-center justify-center rounded-full bg-indigo-100 font-semibold text-indigo-700">
              BN
            </div>
          </Tooltip>
          <div className="min-w-0 flex-1">
            <p className="hidden md:block truncate text-sm font-semibold text-gray-900">
              Biniyam Nibret
            </p>
            <p className="hidden md:block text-xs text-gray-500">
              Administrator
            </p>
          </div>

          <Tooltip content="Log out">
            <button
              type="button"
              aria-label="Log out"
              className="rounded-lg p-2 text-gray-400 hover:bg-gray-100 hover:text-gray-700"
            >
              <LogOut size={18} />
            </button>
          </Tooltip>
        </div>
      </div>
    </aside>
  );
};

export default Sidebar;
