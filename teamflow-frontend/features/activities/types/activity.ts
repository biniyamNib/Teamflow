export type Activity = {
    id: string;
    workspaceId: string;
    userId: string | null;
    userName: string;
    action: string;
    target: string;
    projectId: string | null;
    taskId: string | null;
    createdAt: string;
}

export type ActivitiesResponse = {
    success: boolean;
    message: string;
    data: {
        activities: Activity[];
    }
}