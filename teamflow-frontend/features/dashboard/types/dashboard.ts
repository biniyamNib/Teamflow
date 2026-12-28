export type ProjectStatus = "Planning" | "In Progress" | "Completed" | "Cancelled";
export type TaskStatus = "Todo" | "In Progress" | "Completed" ;

export type Task = {
  id: number;
  title: string;
  status: TaskStatus;
  projectId: number;
};

export type Project = {
  id: number;
  name: string;
  status: ProjectStatus;
};
