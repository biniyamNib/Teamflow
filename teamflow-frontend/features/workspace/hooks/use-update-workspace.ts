import { useMutation, useQueryClient } from "@tanstack/react-query";
import { UpdateWorkspacePayload } from "../types/workspace";
import { updateWorkspace } from "../services/workspace-service";

const useUpdateWorkspace = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({
      workspaceId,
      payload,
    }: {
      workspaceId: string;
      payload: UpdateWorkspacePayload;
    }) => updateWorkspace(workspaceId, payload),
    onSuccess: () => {
      return queryClient.invalidateQueries({
        queryKey: ["workspaces",],
        exact: true,
      });
    },
  });
};

export default useUpdateWorkspace;
