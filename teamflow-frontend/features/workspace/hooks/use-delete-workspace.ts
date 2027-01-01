import { useMutation, useQueryClient } from "@tanstack/react-query";
import { deleteWorkspace } from "../services/workspace-service";

const useDeleteWorkspace = () => {
    const queryClient = useQueryClient();

    return useMutation({
        mutationFn: (workspaceId: string) => deleteWorkspace(workspaceId),
        onSuccess: (_data, workspaceId) => {
            queryClient.removeQueries({
                queryKey: ["workspaces", workspaceId],
                exact: true,
            })
            queryClient.invalidateQueries({
                queryKey: ["workspaces"],
            })
        }
    })
}

export default useDeleteWorkspace;