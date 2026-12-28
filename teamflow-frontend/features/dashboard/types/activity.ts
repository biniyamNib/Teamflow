export type Activity = {
    id: number;
    user: string;
    action: string;
    target: string;
    type: "task" | "member" | "comment";
    createdAt: string;
}