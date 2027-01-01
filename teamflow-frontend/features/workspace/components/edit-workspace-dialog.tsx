"use client";

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Form, Formik, FormikHelpers } from "formik";
import { Button } from "@/components/ui/button";
import { FormikInput } from "@/components/formik/input";
import { FormikTextarea } from "@/components/formik/textarea";
import {
  createWorkspaceSchema,
  type CreateWorkspaceFormValues,
} from "../schemas/create-workspace-schema";
import { toast } from "sonner";
import useUpdateWorkspace from "../hooks/use-update-workspace";
import axios from "axios";

type EditWorkspaceDialogProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  workspace: {
    id: string;
    name: string;
    description: string;
  };
};

function validateUpdateWorkspace(values: CreateWorkspaceFormValues) {
  const result = createWorkspaceSchema.safeParse(values);
  if (result.success) {
    return {};
  }

  return result.error.issues.reduce(
    (errors, issue) => {
      const fieldName = issue.path[0] as keyof CreateWorkspaceFormValues;

      if (!errors[fieldName]) {
        errors[fieldName] = issue.message;
      }

      return errors;
    },
    {} as Partial<Record<keyof CreateWorkspaceFormValues, string>>,
  );
}

const EditWorkspaceDialog = ({
  open,
  onOpenChange,
  workspace,
}: EditWorkspaceDialogProps) => {
  const { mutateAsync, isPending } = useUpdateWorkspace();

  const initialValues: CreateWorkspaceFormValues = {
    name: workspace.name,
    description: workspace.description,
  };

  const handleSubmit = async (
    values: CreateWorkspaceFormValues,
    helpers: FormikHelpers<CreateWorkspaceFormValues>,
  ) => {
    try {
      helpers.setStatus(undefined);
      helpers.setFieldError("name", undefined);

      const payload = createWorkspaceSchema.parse(values);

      await mutateAsync({
        workspaceId: workspace.id,
        payload,
      });

      toast.success("Workspace updated successfully!");

      onOpenChange(false);
      helpers.resetForm();
    } catch (error) {
      if (axios.isAxiosError(error)) {
        const statusCode = error.response?.status;
        const message = error.response?.data?.message;

        if (statusCode === 409) {
          helpers.setFieldError(
            "name",
            typeof message === "string"
              ? message
              : "A workspace with this name already exists.",
          );
          return;
        }
        helpers.setStatus(
          typeof message === "string"
            ? message
            : "Unable to update workspace. Please try again.",
        );
      } else {
        helpers.setStatus("Something went wrong. Please try again.");
      }
    }
  };

  return (
    <Dialog
      open={open}
      onOpenChange={(nextOpen) => {
        if (isPending && !nextOpen) return;
        onOpenChange(nextOpen);
      }}
    >
      <DialogContent className="w-full rounded-xl border border-slate-200 bg-white p-6 text-slate-900 shadow-2xl sm:max-w-lg">
        <DialogHeader>
          <DialogTitle className="text-xl font-semibold">
            Edit workspace
          </DialogTitle>
          <DialogDescription>
            Update your workspace name and description.
          </DialogDescription>
        </DialogHeader>

        <Formik
          initialValues={initialValues}
          validate={validateUpdateWorkspace}
          enableReinitialize
          onSubmit={handleSubmit}
        >
          <Form className="space-y-5">
            {/* Workspace Name */}
            <div className="space-y-2">
              <FormikInput
                id="name"
                name="name"
                label="Workspace name"
                type="text"
                placeholder="e.g. Marketing Team"
                className="h-11 w-full rounded-lg border border-slate-200 bg-slate-50 px-3 text-sm text-slate-900 outline-none transition-all placeholder:text-slate-400 hover:border-slate-300 focus:border-blue-500 focus:bg-white focus:ring-2 focus:ring-blue-100"
              />

              <p className="text-xs text-slate-500">
                Choose a name that describes your workspace.
              </p>
            </div>

            {/* Workspace Description */}
            <FormikTextarea
              id="description"
              name="description"
              label="Description (Optional)"
              rows={4}
              placeholder="What is this workspace for?"
              className="w-full resize-none rounded-lg border border-slate-200 bg-slate-50 px-3 py-2.5 text-sm text-slate-900 outline-none transition-all placeholder:text-slate-400 hover:border-slate-300 focus:border-blue-500 focus:bg-white focus:ring-2 focus:ring-blue-100"
            />

            <DialogFooter className="gap-2 sm:gap-2">
              <Button
                type="button"
                variant="outline"
                disabled={isPending}
                onClick={() => onOpenChange(false)}
              >
                Cancel
              </Button>

              <Button type="submit" disabled={isPending}>
                {isPending ? "Saving changes..." : "Save changes"}
              </Button>
            </DialogFooter>
          </Form>
        </Formik>
      </DialogContent>
    </Dialog>
  );
};

export default EditWorkspaceDialog;
