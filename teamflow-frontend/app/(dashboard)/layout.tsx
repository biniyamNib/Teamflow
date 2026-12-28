import Navbar from "@/components/common/navbar/navbar";
import Sidebar from "@/components/common/sidebar/sidebar";
import ProtectedRoute from "@/features/auth/components/protected-route";

type DashboardLayoutProps = {
  children: React.ReactNode;
};

export default function DashboardLayout({ children }: DashboardLayoutProps) {
  return (
    <ProtectedRoute>
      <div className="flex h-screen overflow-hidden bg-gray-50">
        <Sidebar />

        <div className="flex min-h-0 min-w-0 flex-1 flex-col">
          <Navbar />

          <main className="min-h-0 flex-1 overflow-y-auto p-8">{children}</main>
        </div>
      </div>
    </ProtectedRoute>
  );
}
