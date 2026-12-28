import { apiClient } from "@/lib/api/client";
import { API_ENDPOINTS } from "@/lib/api/endpoints";

export type Workspace = {
    id: string;
    name: string;
    description: string;
    role: string;
    createdAt: string;
}

export type WorkspaceResponse = {
    success: boolean;
    message: string;
    data: {
        workspaces: Workspace[]
    };
}

export type CreateWorkspacePayload = {
    name: string;
    description: string;
}

export type CreateWorkspaceResponse = {
    success: boolean;
    message: string;
    data: {
        workspace: Workspace
    };
}

export async function getWorkspaces() : Promise<Workspace[]> {
    const response = await apiClient.get<WorkspaceResponse>(API_ENDPOINTS.workspaces.list);
    return response.data.data.workspaces;
}

export async function createWorkspace(payload: CreateWorkspacePayload): Promise<Workspace>{
    const response = await apiClient.post<CreateWorkspaceResponse>(API_ENDPOINTS.workspaces.create, payload);
    return response.data.data.workspace;
}

