import type { Project, Task } from "@/features/dashboard/types/dashboard";

export const projects: Project[] = [
  { id: 1, name: "Website Redesign", status: "In Progress" },
  { id: 2, name: "Mobile App", status: "Planning" },
  { id: 3, name: "Marketing Campaign", status: "Completed" },
  { id: 4, name: "CRM Integration", status: "In Progress" },
  { id: 5, name: "Legacy Migration", status: "Cancelled" },
];

export const tasks: Task[] = [
  { id: 1, title: "Create wireframes", status: "Completed", projectId: 1 },
  { id: 2, title: "Build homepage", status: "In Progress", projectId: 1 },
  { id: 3, title: "Design dashboard", status: "Todo", projectId: 2 },
  { id: 4, title: "Setup authentication", status: "Completed", projectId: 2 },
  { id: 5, title: "Prepare campaign", status: "In Progress", projectId: 3 },
  { id: 6, title: "Create API", status: "Todo", projectId: 4 },
  { id: 7, title: "Write documentation", status: "Completed", projectId: 4 },
  { id: 8, title: "Review requirements", status: "Todo", projectId: 5 },
];
