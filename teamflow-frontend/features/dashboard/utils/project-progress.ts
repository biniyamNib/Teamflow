import type { Task } from "../types/dashboard";

export function getProjectProgress (projectId: string, tasks: Task[]) {
    const projectTasks = tasks.filter((task) => task.projectId === projectId);
    const totalTasks = projectTasks.length;

    if (totalTasks === 0) {
        return 0;
    }

    const completedTasks = projectTasks.filter((task) => task.status === "Completed").length;
    
    const progress = Math.round(( completedTasks / totalTasks ) * 100);

    return progress;
}