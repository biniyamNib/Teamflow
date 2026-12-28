import DashboardHeader from "@/features/dashboard/components/dashboard-header";
import DashboardStats from "@/features/dashboard/components/dashboard-stats";
import ProjectOverview from "@/features/dashboard/components/project-overview";
import RecentActivity from "@/features/dashboard/components/recent-activity";
import TaskProgress from "@/features/dashboard/components/task-progress";

const Dashboard = () => {
  return (
    <div className="space-y-8 overflow">
      <DashboardHeader />
      <DashboardStats />
      <div className="grid grid-cols-1 gap-6 xl:grid-cols-3">
        <div className="xl:col-span-2">
          <ProjectOverview />
        </div>
        <div className="space-y-6">
          <TaskProgress />
          <RecentActivity />
        </div>
      </div>
    </div>
  );
};

export default Dashboard;
