"use client";

import { Building2, RefreshCw } from "lucide-react";
import { useParams } from "next/navigation";
import useWorkspace from "@/features/workspace/hooks/use-workspace";
import Skeleton from "@/components/ui/skeleton";
import { Button } from "@/components/ui/button";
import axios from "axios";

function getWorkspaceErrorMessage(error: unknown) {
  if (!axios.isAxiosError(error)) {
    return "Something went wrong. Please try again.";
  }

  if (!error.response) {
    return "Unable to connect. Please check your internet connection.";
  }

  switch (error.response.status) {
    case 404:
      return "Workspace not found. It may have been deleted or you don't have access.";

    case 401:
      return "Your session has expired. Please log in again.";

    default:
      return "Unable to load workspace. Please try again later.";
  }
}

const WorkspaceDetailPage = () => {
  const params = useParams<{ workspaceId: string }>();
  const workspaceId = params.workspaceId;
  const {
    data: workspace,
    isSuccess,
    isPending,
    isError,
    error,
    refetch,
  } = useWorkspace(workspaceId);

  return (
    <div className="space-y-8">
      {/* Workspace Header */}

      <section className="rounded-xl border border-slate-200 bg-white p-6 shadow-sm">
        {isPending && (
          <div className="flex items-center gap-4">
            <Skeleton className="size-14 rounded-xl" />
            <div className="flex-1 space-y-3">
              <Skeleton className="h-6 w-48" />
              <Skeleton className="h-4 w-64" />
            </div>
          </div>
        )}

        {isError && (
          <div className="py-4 text-center">
            {/* <h3 className="font-semibold text-slate-900">
              Unable to load workspace
            </h3> */}
            <p className="mt-2 text-sm text-slate-500">
              {getWorkspaceErrorMessage(error)}
            </p>
            <Button className="mt-4" onClick={() => refetch()}>
              <RefreshCw size={15} className="mr-2" />
              Try again
            </Button>
          </div>
        )}

        {isSuccess && (
          <div className="flex flex-wrap items-center gap-4">
            <div className="flex size-14 items-center justify-center rounded-xl bg-blue-50 text-blue-600">
              <Building2 size={28} />
            </div>

            <div className="min-w-0 flex-1">
              <h1 className="text-2xl font-bold text-slate-900">
                {workspace.name}
              </h1>
              <p className="mt-1 text-sm text-slate-500">
                {workspace.description || "No description provided."}
              </p>
            </div>

            <span className="rounded-full bg-blue-50 px-3 py-1 text-xs font-medium capitalize text-blue-700">
              {workspace.role}
            </span>
          </div>
        )}
      </section>

      {/* Workspace Statistics */}
      <section className="grid grid-cols-1 gap-5 sm:grid-cols-3">
        {/* Projects */}
        {/* Tasks */}
        {/* Members */}
      </section>

      {/* Workspace Content */}
      <section className="rounded-xl border border-slate-200 bg-white p-6 shadow-sm">
        <h2 className="text-lg font-semibold text-slate-900">
          Workspace Overview
        </h2>
      </section>
    </div>
  );
};

export default WorkspaceDetailPage;
