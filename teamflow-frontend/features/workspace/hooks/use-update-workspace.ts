import { useMutation, useQueryClient } from "@tanstack/react-query";
import { UpdateWorkspacePayload } from "../types/workspace";
import { updateWorkspace } from "../services/workspace-service";

export type UpdateWorkspaceVariables = {
  workspaceId: string;
  payload: UpdateWorkspacePayload;
};

const useUpdateWorkspace = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ workspaceId, payload }: UpdateWorkspaceVariables) =>
      updateWorkspace(workspaceId, payload),
    onSuccess: () => {
      return queryClient.invalidateQueries({
        queryKey: ["workspaces"],
      });
    },
  });
};

export default useUpdateWorkspace;
