import NavbarSkeleton from "@/components/common/navbar/navbar-skeleton";
import SidebarSkeleton from "@/components/common/sidebar/sidebar-skeleton";

export default function Loading() {
  return (
    <div className="flex h-screen overflow-hidden bg-gray-50">
      <SidebarSkeleton />

      <div className="flex min-h-0 min-w-0 flex-1 flex-col">
        <NavbarSkeleton />

        <main className="min-h-0 flex-1 overflow-y-auto p-8">
          {/* Main content placeholder */}
        </main>
      </div>
    </div>
  );
}
