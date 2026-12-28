import type { Task } from "../types/dashboard";

export function getTaskProgress(tasks: Task[]) {
  const totalTasks = tasks.length;

  const completedTasks = tasks.filter(
    (task) => task.status === "Completed",
  ).length;

  const todoTasks = tasks.filter(
    (task) => task.status === "Todo",
  ).length;

  const completionPercentage =
    totalTasks === 0
      ? 0
      : Math.round((completedTasks / totalTasks) * 100);

  return {
    totalTasks,
    completedTasks,
    todoTasks,
    completionPercentage,
  };
}