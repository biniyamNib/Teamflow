import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Form, Formik, FormikHelpers, useFormikContext } from "formik";
import { Button } from "@/components/ui/button";
import { FormikInput } from "@/components/formik/input";
import { FormikTextarea } from "@/components/formik/textarea";
import {
  createWorkspaceSchema,
  type CreateWorkspaceFormValues,
} from "../schemas/create-workspace-schema";
import useCreateWorkspace from "../hooks/use-create-workspace";
import { toast } from "sonner";
import axios from "axios";

type CreateWorkspaceDialogProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
};

const initialValues: CreateWorkspaceFormValues = {
  name: "",
  description: "",
};

function validateCreateWorkspace(values: CreateWorkspaceFormValues) {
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

function FormStatus() {
  const { status } = useFormikContext<CreateWorkspaceFormValues>();

  if (typeof status !== "string" || !status) return null;

  return (
    <div className="rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">
      {status}
    </div>
  );
}

const CreateWorkspaceDialog = ({
  open,
  onOpenChange,
}: CreateWorkspaceDialogProps) => {
  const { mutateAsync, isPending } = useCreateWorkspace();
  const handleSubmit = async (
    values: CreateWorkspaceFormValues,
    helpers: FormikHelpers<CreateWorkspaceFormValues>,
  ) => {
    try {
      helpers.setStatus(undefined);
      helpers.setFieldError("name", undefined);

      const payload = createWorkspaceSchema.parse(values);

      await mutateAsync(payload);

      toast.success("Workspace created successfully!");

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
            : "Unable to create workspace. Please try again.",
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
            Create a workspace
          </DialogTitle>

          <DialogDescription>
            Create a workspace to organize your projects, tasks, and team
            members.
          </DialogDescription>
        </DialogHeader>
        <Formik
          validate={validateCreateWorkspace}
          initialValues={initialValues}
          onSubmit={handleSubmit}
        >
          <Form className="space-y-5">
            <FormStatus />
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
                onClick={() => onOpenChange(false)}
                disabled={isPending}
                className="cursor-pointer"
              >
                Cancel
              </Button>

              <Button
                type="submit"
                disabled={isPending}
                className="cursor-pointer"
              >
                {isPending ? "Creating workspace..." : "Create workspace"}
              </Button>
            </DialogFooter>
          </Form>
        </Formik>
      </DialogContent>
    </Dialog>
  );
};

export default CreateWorkspaceDialog;
