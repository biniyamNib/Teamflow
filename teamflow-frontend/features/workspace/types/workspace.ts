export type WorkspaceRole = "owner" | "admin" | "member";

export type Workspace = {
    id: string;
    name: string;
    description: string;
    role: WorkspaceRole;
    createdAt: string;
}

export type User = {
    id: string;
    name: string;
    email: string;
    createdAt: string;
}

export type CreateWorkspacePayload = {
    name: string;
    description: string;
}

export type UpdateWorkspacePayload = {
    name: string;
    description: string;
}

export type WorkspaceResponse = {
    success: boolean;
    message: string;
    data: {
        workspaces: Workspace[]
    };
}

export type SingleWorkspaceResponse = {
  success: boolean;
  message: string;
  data: {
    workspace: Workspace;
  };
};