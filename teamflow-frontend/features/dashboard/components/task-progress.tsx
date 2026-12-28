import { tasks } from "../data/dashboard-data";
import { getTaskProgress } from "../utils/task-progress";

const TaskProgress = () => {
  const taskProgress = getTaskProgress(tasks);
  console.log(getTaskProgress([]))
  return (
    <section className="rounded-xl border border-gray-200 bg-white p-5">
      <h2 className="font-semibold text-gray-900">Task Progress</h2>
      <p className="mt-1 text-sm text-gray-500">Your overall task completion</p>

      <div className="mt-8 flex items-center justify-around">
        <div className="text-center">
          <p className="text-3xl font-bold text-indigo-600">{taskProgress.completionPercentage}%</p>
          <p className="mt-1 text-sm text-gray-500">Completed</p>
        </div>

        <div className="h-12 border-l border-gray-200" />

        <div className="text-center">
          <p className="text-3xl font-bold text-gray-900">{taskProgress.todoTasks}</p>
          <p className="mt-1 text-sm text-gray-500">Pending</p>
        </div>
      </div>
    </section>
  );
};

export default TaskProgress;
