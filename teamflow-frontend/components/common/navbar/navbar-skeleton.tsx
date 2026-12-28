import Skeleton from "../../ui/Skeleton";

const NavbarSkeleton = () => {
  return (
    <header
      aria-hidden="true"
      className="sticky top-0 z-10 flex h-20 shrink-0 items-center justify-between border-b border-gray-200 bg-white px-8"
    >
      {/* Page Title and Description */}
      <div className="space-y-2">
        <Skeleton className="h-6 w-36" />
        <Skeleton className="h-3 w-56" />
      </div>

      {/* Search, Notifications and Profile */}
      <div className="flex items-center gap-6">
        {/* Search */}
        <Skeleton className="h-10 w-64 rounded-lg" />

        {/* Notifications */}
        <Skeleton className="h-10 w-10 rounded-full" />

        {/* User Profile */}
        <div className="flex items-center gap-3">
          <Skeleton className="h-10 w-10 rounded-full" />
          <Skeleton className="h-4 w-4 rounded-sm" />
        </div>
      </div>
    </header>
  );
};

export default NavbarSkeleton;
