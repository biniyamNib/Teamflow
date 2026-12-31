import { apiClient } from "@/lib/api/client";
import { 
    Workspace, 
    WorkspaceResponse, 
    SingleWorkspaceResponse, 
    CreateWorkspacePayload,  
    UpdateWorkspacePayload,
} from "../types/workspace";
import { API_ENDPOINTS } from "@/lib/api/endpoints";

export async function getWorkspaces() : Promise<Workspace[]> {
    const response = await apiClient.get<WorkspaceResponse>(API_ENDPOINTS.workspaces.list);
    return response.data.data.workspaces;
}

export async function createWorkspace(payload: CreateWorkspacePayload): Promise<Workspace>{
    const response = await apiClient.post<SingleWorkspaceResponse>(API_ENDPOINTS.workspaces.create, payload);
    return response.data.data.workspace;
}

export async function getWorkspaceById(workspaceId: string): Promise<Workspace> {
    const response = await apiClient.get<SingleWorkspaceResponse>(API_ENDPOINTS.workspaces.detail(workspaceId));
    return response.data.data.workspace;
}

export async function updateWorkspace(workspaceId: string, payload: UpdateWorkspacePayload): Promise<Workspace> {
    const response = await apiClient.put<SingleWorkspaceResponse>(API_ENDPOINTS.workspaces.update(workspaceId), payload)
    return response.data.data.workspace;
}

export async function deleteWorkspace(workspaceId: string): Promise<void> {
    await apiClient.delete(API_ENDPOINTS.workspaces.delete(workspaceId));
}