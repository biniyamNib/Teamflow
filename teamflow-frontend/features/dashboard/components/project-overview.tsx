import { ArrowRight } from "lucide-react";
import { projects, tasks } from "../data/dashboard-data";
import { getProjectProgress } from "../utils/project-progress";
import cn from "@/lib/utils";

const ProjectOverview = () => {
  return (
    <section className="rounded-xl border border-gray-200 bg-white p-5">
      <div className="mb-6 flex items-center justify-between">
        <div>
          <h2 className="font-semibold text-gray-900">Recent Projects</h2>
          <p className="mt-1 text-sm text-gray-500">
            Track your project progress
          </p>
        </div>

        <button className="flex items-center gap-2 text-sm font-medium text-indigo-600">
          View all <ArrowRight size={16} />
        </button>
      </div>

      <div className="space-y-6">
        {projects.map((project) => {
          const progress = getProjectProgress(project.id, tasks);
          console.log(getProjectProgress(1, []))
          const progressColor =
            progress < 25
              ? "bg-red-500"
              : progress < 50
                ? "bg-orange-500"
                : progress < 75
                  ? "bg-yellow-500"
                  : "bg-green-500";
          return (
            <div key={project.id}>
              <div className="mb-2 flex justify-between">
                <span className="text-sm font-medium">{project.name}</span>
                <span className="text-sm text-gray-500">{progress}%</span>
              </div>
              <div className="h-2 rounded-full bg-gray-100">
                <div
                  className={cn("h-full rounded-full", progressColor)}
                  style={{ width: `${progress}%` }}
                />
              </div>
              <p className="mt-2 text-xs text-gray-500">{project.status}</p>
            </div>
          );
        })}
      </div>
    </section>
  );
};

export default ProjectOverview;
