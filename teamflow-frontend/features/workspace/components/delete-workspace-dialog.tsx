
"use client";

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Trash2, AlertTriangle } from "lucide-react";

type DeleteWorkspaceDialogProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  workspaceName: string;
  isPending: boolean;
  onConfirm: () => void;
};

const DeleteWorkspaceDialog = ({
  open,
  onOpenChange,
  workspaceName,
  isPending,
  onConfirm,
}: DeleteWorkspaceDialogProps) => {
  return (
    <AlertDialog
      open={open}
      onOpenChange={(nextOpen) => {
        if (isPending && !nextOpen) return;
        onOpenChange(nextOpen);
      }}
    >
      <AlertDialogContent className="w-[calc(100%-2rem)] max-w-md gap-0 rounded-2xl border border-slate-200 bg-white p-6 shadow-xl">
        <AlertDialogHeader className="gap-4 text-left">
          <div className="flex size-12 items-center justify-center rounded-xl bg-red-50 text-red-600">
            <Trash2 size={22} />
          </div>

          <div className="space-y-2">
            <AlertDialogTitle className="text-xl font-semibold tracking-tight text-slate-900">
              Delete workspace?
            </AlertDialogTitle>

            <AlertDialogDescription className="text-sm leading-6 text-slate-500">
              You&apos;re about to permanently delete{" "}
              <span className="font-semibold text-slate-800">
                {workspaceName}
              </span>
              . This action cannot be undone.
            </AlertDialogDescription>
          </div>
        </AlertDialogHeader>

        <div className="mt-5 flex gap-3 rounded-xl border border-red-100 bg-red-50/70 p-4">
          <AlertTriangle
            size={19}
            className="mt-0.5 shrink-0 text-red-600"
          />

          <div className="space-y-1">
            <p className="text-sm font-semibold text-red-800">
              All workspace data will be deleted
            </p>
            <p className="text-xs leading-5 text-red-700">
              This includes all associated projects, tasks, activities, and
              workspace memberships.
            </p>
          </div>
        </div>

        <AlertDialogFooter className="mt-6 flex-col-reverse gap-2 sm:flex-row sm:gap-3">
          <AlertDialogCancel
            disabled={isPending}
            className="mt-0 h-10 w-full cursor-pointer rounded-lg border-slate-200 bg-white px-4 text-sm font-medium text-slate-700 hover:bg-slate-50 sm:w-auto"
          >
            Cancel
          </AlertDialogCancel>

          <AlertDialogAction
            onClick={onConfirm}
            disabled={isPending}
            className="h-10 w-full cursor-pointer rounded-lg bg-red-600 px-4 text-sm font-medium text-white shadow-sm hover:bg-red-700 focus-visible:ring-red-500 sm:w-auto"
          >
            {isPending ? "Deleting..." : "Delete workspace"}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
};

export default DeleteWorkspaceDialog;
