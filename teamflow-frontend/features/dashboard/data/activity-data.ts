import type { Activity } from "../types/activity";

export const activities: Activity[] = [
      {
    id: 1,
    user: "Sarah",
    action: "completed a task",
    target: "Homepage Design",
    type: "task",
    createdAt: "2026-12-23T14:30:00.000Z",
  },
  {
    id: 2,
    user: "Michael",
    action: "joined the team",
    target: "",
    type: "member",
    createdAt: "2026-12-23T12:15:00.000Z",
  },
  {
    id: 3,
    user: "John",
    action: "added a comment to",
    target: "Mobile App",
    type: "comment",
    createdAt: "2026-12-23T09:45:00.000Z",
  },
]