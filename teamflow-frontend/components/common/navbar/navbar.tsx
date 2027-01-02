'use client'

import useWorkspaceStore from "@/features/workspace/store/workspace-store";
import { Search, Bell, ChevronDown } from "lucide-react";

const Navbar = () => {
  const setActiveWorkspace = useWorkspaceStore(
    (state) => state.setActiveWorkspace,
  );
  return (
    <header className="sticky w-full top-0 z-10 flex flex-row h-20 shrink-0 items-center justify-between overflow-hidden border-b border-gray-200 bg-white px-8">
      {/* Page information */}
      <p className="hidden lg:block mt-1 text-sm text-gray-500">
        Welcome back! Here&apos;s what&apos;s happening with your workspace.
      </p>

      {/* Right section */}
      <div className="flex items-center gap-6">
        {/* Search */}
        <div className="relative w-auto">
          <Search
            size={18}
            className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400"
          />

          <input
            type="text"
            placeholder="Search anything..."
            className="h-10 w-full rounded-lg border border-gray-200 bg-gray-50 pl-10 pr-4 text-sm text-gray-700 outline-none transition-colors placeholder:text-gray-400 focus:border-indigo-400 focus:bg-white"
          />
        </div>

        {/* Notifications */}
        <button
          type="button"
          aria-label="Notifications"
          className="relative rounded-lg p-2 text-gray-500 transition-colors hover:bg-gray-100 hover:text-gray-900"
        >
          <Bell size={21} />

          <span className="absolute right-2 top-2 size-2 rounded-full bg-red-500 ring-2 ring-white" />
        </button>

        {/* User profile */}
        <button
          type="button"
          className="flex items-center gap-3 border-l border-gray-200 pl-6"
        >
          <div className="flex size-10 items-center justify-center rounded-full bg-indigo-100 text-sm font-semibold text-indigo-700">
            BN
          </div>

          <div className="text-left flex items-center justify-center">
            <p className="hidden sm:inline text-sm font-semibold text-gray-900">
              Biniyam Nibret
            </p>

            <p className="hidden md:inline text-xs text-gray-500">
              Administrator
            </p>
          </div>
          <span className="hidden md:block">
            <ChevronDown size={16} className="text-gray-400" />
          </span>
        </button>
      </div>
    </header>
  );
};

export default Navbar;
