import { useQuery } from "@tanstack/react-query";

import { getWorkspaceById } from "../services/workspace-service";

const useWorkspace = (workspaceId: string) => {
  return useQuery({
    queryKey: ["workspaces", workspaceId],
    queryFn: () => getWorkspaceById(workspaceId),
    enabled: Boolean(workspaceId),
  });
};

export default useWorkspace;
