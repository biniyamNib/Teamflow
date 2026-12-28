import { FolderKanban, ListChecks, Clock, CheckCircle2 } from "lucide-react";
import { projects, tasks } from "../data/dashboard-data";
import { getDashboardStats } from "../utils/dashboard-stats";

const DashboardStats = () => {
    const dashboardStats = getDashboardStats(projects, tasks);
    console.log(getDashboardStats([], []));
  return (
    <div className="grid grid-cols-1 gap-5 sm:grid-cols-2 xl:grid-cols-4">
      <div className="rounded-xl border border-gray-200 bg-white p-5">
        <div className="flex items-center justify-between">
          <p className="text-sm text-gray-500">Total Projects</p>
          <FolderKanban className="text-indigo-600" size={20} />
        </div>
        <h2 className="mt-4 text-2xl font-bold text-gray-900">
          {dashboardStats.totalProjects}
        </h2>
        <p className="mt-1 text-xs text-green-600">+2 this month</p>
      </div>

      <div className="rounded-xl border border-gray-200 bg-white p-5">
        <div className="flex items-center justify-between">
          <p className="text-sm text-gray-500">Total Tasks</p>
          <ListChecks className="text-blue-600" size={20} />
        </div>
        <h2 className="mt-4 text-2xl font-bold text-gray-900">
          {dashboardStats.totalTasks}
        </h2>
        <p className="mt-1 text-xs text-green-600">+8 this week</p>
      </div>

      <div className="rounded-xl border border-gray-200 bg-white p-5">
        <div className="flex items-center justify-between">
          <p className="text-sm text-gray-500">In Progress</p>
          <Clock className="text-orange-500" size={20} />
        </div>
        <h2 className="mt-4 text-2xl font-bold text-gray-900">
          {dashboardStats.inProgressTasks}
        </h2>
        <p className="mt-1 text-xs text-gray-500">Across all projects</p>
      </div>

      <div className="rounded-xl border border-gray-200 bg-white p-5">
        <div className="flex items-center justify-between">
          <p className="text-sm text-gray-500">Completed Tasks</p>
          <CheckCircle2 className="text-green-600" size={20} />
        </div>
        <h2 className="mt-4 text-2xl font-bold text-gray-900">
          {dashboardStats.completedTasks}
        </h2>
        <p className="mt-1 text-xs text-green-600">+12 this week</p>
      </div>
    </div>
  );
};

export default DashboardStats;
