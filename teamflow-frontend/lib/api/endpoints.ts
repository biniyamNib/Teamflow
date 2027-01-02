
export const API_ENDPOINTS = {
  health: {
    check: "/health",
  },
  auth: {
    register: "/auth/register",
    login: "/auth/login",
    logout: "/auth/logout",
    refresh: "/auth/refresh",
    me: "/auth/me",
  },
  workspaces: {
    list: "/workspaces",
    create: "/workspaces",
    detail: (workspaceId: string) =>
      `/workspaces/${encodeURIComponent(workspaceId)}`,
    update: (workspaceId: string) =>
      `/workspaces/${encodeURIComponent(workspaceId)}`,
    delete: (workspaceId: string) =>
      `/workspaces/${encodeURIComponent(workspaceId)}`,
    // activities: (workspaceId: string) => 
    //   `/workspace/${encodeURIComponent(workspaceId)}/activities`
  },
  activities: {
    list: (workspaceId: string) => 
      `/workspaces/${encodeURIComponent(workspaceId)}/activities`
  }
} as const;
