"use client";

import Skeleton from "@/components/ui/skeleton";
import useWorkspaces from "../hooks/use-workspaces";
import WorkspaceCard from "./workspace-card";
import { Button } from "@/components/ui/button";
import { RefreshCw } from "lucide-react";
import CreateWorkspaceDialog from "./create-workspace-dialog";
import { useState } from "react";

const WorkspaceList = () => {
  const {
    data: workspaces,
    isSuccess,
    isFetching,
    isPending,
    isError,
    error,
    refetch,
  } = useWorkspaces();

  const [open, setOpen] = useState(false);

  return (
    <section className="space-y-6">
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h2 className="text-xl font-semibold text-slate-900">
            Your Workspaces
          </h2>
          <p className="mt-1 text-sm text-slate-500">
            Manage and access your workspaces.
          </p>
        </div>

        <div className="flex items-center gap-4">
          {isFetching && !isPending && (
            <div className="flex items-center gap-2 text-sm text-slate-400">
              <RefreshCw size={14} className="animate-spin" />
              Refreshing...
            </div>
          )}

          <Button className="cursor-pointer" onClick={() => setOpen(true)}>
            Create Workspace
          </Button>
        </div>
      </div>

      {isPending && (
        <div className="grid grid-cols-1 gap-5 md:grid-cols-2 xl:grid-cols-3">
          {Array.from({ length: 3 }).map((_, index) => (
            <Skeleton key={index} className="h-48 w-full rounded-xl" />
          ))}
        </div>
      )}

      {isError && (
        <div className="flex flex-col items-center justify-center rounded-xl border border-red-50/50 px-6 py-12 text-center">
          <h3 className="font-semibold text-slate-900">
            Unable to load workspaces
          </h3>
          <p className="mt-2 max-w-md text-sm text-slate-500">
            {error.message || "Something went wrong. Please try again."}
          </p>
          <Button variant="outline" className="mt-5" onClick={() => refetch()}>
            <RefreshCw size={15} className="mr-2" />
            Try again
          </Button>
        </div>
      )}

      {isSuccess && workspaces?.length === 0 && (
        <div className="flex flex-col items-center justify-center rounded-xl border border-dashed border-slate-300 bg-white px-6 py-16 text-center">
          <h3 className="text-lg font-semibold text-slate-800">
            No workspaces yet
          </h3>
          <p className="mt-2 max-w-sm text-sm leading-6 text-slate-500">
            You don&apos;t have any workspaces yet. Create one to start
            organizing your projects and collaborating with your team.
          </p>
        </div>
      )}

      {isSuccess && workspaces.length > 0 && (
        <div className="grid grid-cols-1 gap-5 md:grid-cols-2 xl:grid-cols-3">
          {workspaces.map((workspace) => (
            <WorkspaceCard
              key={workspace.id}
              id={workspace.id}
              name={workspace.name}
              description={workspace.description}
              role={workspace.role}
              createdAt={workspace.createdAt}
            />
          ))}
        </div>
      )}

      <CreateWorkspaceDialog open={open} onOpenChange={setOpen} />
    </section>
  );
};

export default WorkspaceList;
