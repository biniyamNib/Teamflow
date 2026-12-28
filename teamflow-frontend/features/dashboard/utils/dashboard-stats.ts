import type { Project, Task } from "@/features/dashboard/types/dashboard";

export function getDashboardStats(
    projects: Project[], 
    tasks: Task[]
  ) {
  const totalProjects = projects.length;
  const totalTasks = tasks.length;

  const inProgressTasks = tasks.filter(
    (task) => task.status === "In Progress",
  ).length;
  const completedTasks = tasks.filter(
    (task) => task.status === "Completed",
  ).length;

  return {
    totalProjects,
    totalTasks,
    inProgressTasks,
    completedTasks,
  };
}
