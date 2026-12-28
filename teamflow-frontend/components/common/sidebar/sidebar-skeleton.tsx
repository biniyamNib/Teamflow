import Skeleton from "../../ui/Skeleton";

export default function SidebarSkeleton() {
  return (
    <aside
      aria-hidden="true"
      className="sticky top-0 flex h-screen w-64 shrink-0 flex-col border-r border-gray-200 bg-white p-5"
    >
      {/* Branding */}
      <div className="mb-10 flex items-center gap-3">
        <Skeleton className="h-9 w-9 rounded-lg" />
        <Skeleton className="h-6 w-28" />
      </div>

      {/* Workspace Navigation */}
      <div className="flex-1 space-y-3">
        <Skeleton className="mb-5 h-3 w-20" />

        {Array.from({ length: 4 }).map((_, index) => (
          <div
            key={index}
            className="flex items-center gap-3 rounded-lg px-3 py-3"
          >
            <Skeleton className="h-5 w-5 rounded-md" />
            <Skeleton className="h-4 w-24" />
          </div>
        ))}
      </div>

      {/* Settings */}
      <div className="mb-6">
        <div className="flex items-center gap-3 rounded-lg px-3 py-3">
          <Skeleton className="h-5 w-5 rounded-md" />
          <Skeleton className="h-4 w-20" />
        </div>
      </div>

      {/* User Profile */}
      <div className="flex items-center gap-3 border-t border-gray-200 pt-5">
        <Skeleton className="h-10 w-10 rounded-full" />

        <div className="flex-1 space-y-2">
          <Skeleton className="h-4 w-24" />
          <Skeleton className="h-3 w-32" />
        </div>

        <Skeleton className="h-5 w-5 rounded-md" />
      </div>
    </aside>
  );
}
