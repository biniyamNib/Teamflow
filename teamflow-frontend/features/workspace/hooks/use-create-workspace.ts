import { useMutation, useQueryClient } from "@tanstack/react-query";
import { createWorkspace } from "../services/workspace-service";
import type { CreateWorkspacePayload } from "../types/workspace";

const useCreateWorkspace = () => {
    const queryClient = useQueryClient();

    return useMutation({
        mutationFn: (payload: CreateWorkspacePayload) => createWorkspace(payload),
        onSuccess: () => {
            return queryClient.invalidateQueries({
                queryKey: ["workspaces"],
                exact: true,
            })
        }
    })
}

export default useCreateWorkspace;