import { apiClient } from "@/lib/api/client";
import type { ActivitiesResponse, Activity } from "../types/activity";
import { API_ENDPOINTS } from "@/lib/api/endpoints";

export async function getActivities(workspaceId: string): Promise<Activity[]> {
    const response = await apiClient.get<ActivitiesResponse>(API_ENDPOINTS.activities.list(workspaceId));
    return response.data.data.activities;
}