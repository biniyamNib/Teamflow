import { create } from "zustand";

type WorkspaceState = {
    activeWorkspaceId: string | null;
    setActiveWorkspace(workspaceId: string): void;
    clearActiveWorkspace(): void;
};

const useWorkspaceStore = create<WorkspaceState>((set) => ({
    activeWorkspaceId: null,
    setActiveWorkspace: (workspaceId) => {
        set({
            activeWorkspaceId: workspaceId
        })
    },
    clearActiveWorkspace: () => {
        set({
            activeWorkspaceId: null
        })
    }
}));

export default useWorkspaceStore;