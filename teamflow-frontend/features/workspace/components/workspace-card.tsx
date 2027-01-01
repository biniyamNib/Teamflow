"use client";

import { useState } from "react";
import {
  Building2,
  ArrowRight,
  MoreHorizontal,
  Pencil,
  Trash2,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { toast } from "sonner";
import { useRouter } from "next/navigation";
import EditWorkspaceDialog from "./edit-workspace-dialog";
import DeleteWorkspaceDialog from "./delete-workspace-dialog";
import useDeleteWorkspace from "../hooks/use-delete-workspace";

type WorkspaceCardProps = {
  id: string;
  name: string;
  description: string;
  role: string;
  createdAt: string;
};

const WorkspaceCard = ({
  id,
  name,
  description,
  role,
  createdAt,
}: WorkspaceCardProps) => {
  const router = useRouter();
  const [editOpen, setEditOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);

  const canEdit = role === "owner" || role === "admin";
  const canDelete = role === "owner";

  const { mutateAsync, isPending } = useDeleteWorkspace();

  const handleDelete = async () => {
    try {
      await mutateAsync(id);

      toast.success("Workspace deleted successfully!");
      setDeleteOpen(false)
    } catch (error) {
      setDeleteOpen(true)
      toast.error("Unable to delete workspace. Please try again.");
    }
  };

  return (
    <>
      <article className="group rounded-xl border border-slate-200 bg-white p-5 shadow-sm transition-all hover:border-blue-300 hover:shadow-md">
        <div className="flex items-start justify-between">
          <div className="flex size-12 items-center justify-center rounded-lg bg-blue-50 text-blue-600">
            <Building2 size={24} />
          </div>

          <div className="flex items-center gap-2">
            <span className="rounded-full bg-slate-100 px-3 py-1 text-xs font-medium capitalize text-slate-600">
              {role}
            </span>

            {(canEdit || canDelete) && (
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button
                    variant="ghost"
                    size="icon"
                    aria-label="Workspace actions"
                  >
                    <MoreHorizontal size={18} />
                  </Button>
                </DropdownMenuTrigger>

                <DropdownMenuContent align="end">
                  {canEdit && (
                    <DropdownMenuItem onSelect={() => setEditOpen(true)}>
                      <Pencil size={16} className="mr-2" />
                      Edit workspace
                    </DropdownMenuItem>
                  )}

                  {canDelete && (
                    <DropdownMenuItem
                      onSelect={() => setDeleteOpen(true)}
                      className="text-red-600 focus:text-red-600"
                    >
                      <Trash2 size={16} className="mr-2" />
                      Delete workspace
                    </DropdownMenuItem>
                  )}
                </DropdownMenuContent>
              </DropdownMenu>
            )}
          </div>
        </div>

        <div className="mt-5">
          <h3 className="text-lg font-semibold text-slate-900">{name}</h3>

          <p className="mt-2 min-h-10 text-sm leading-5 text-slate-500">
            {description || "No description provided."}
          </p>
        </div>

        <div className="mt-5 flex items-center justify-between border-t border-slate-100 pt-4">
          <span className="text-xs text-slate-400">
            Created {new Date(createdAt).toLocaleDateString()}
          </span>

          <Button
            variant="outline"
            size="sm"
            onClick={() => router.push(`/workspaces/${id}`)}
          >
            Open workspace
            <ArrowRight size={15} className="ml-2" />
          </Button>
        </div>
      </article>

      <EditWorkspaceDialog
        open={editOpen}
        onOpenChange={setEditOpen}
        workspace={{ id, name, description }}
      />
      <DeleteWorkspaceDialog
        open={deleteOpen}
        onOpenChange={setDeleteOpen}
        workspaceName={name}
        isPending={isPending}
        onConfirm={handleDelete}
      />
    </>
  );
};

export default WorkspaceCard;
