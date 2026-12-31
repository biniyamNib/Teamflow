import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Form, Formik } from "formik";
import { Button } from "@/components/ui/button";
import { FormikInput } from "@/components/formik/input";
import { FormikTextarea } from "@/components/formik/textarea";
import type { CreateWorkspaceFormValues } from "../schemas/create-workspace-schema";

type CreateWorkspaceDialogProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
};

const initialValues: CreateWorkspaceFormValues = {
  name: "",
  description: "",
};

const CreateWorkspaceDialog = ({
  open,
  onOpenChange,
}: CreateWorkspaceDialogProps) => {
  function validateCreateWorkspace(values: CreateWorkspaceFormValues) {
    
  } 
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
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
        <Formik onSubmit={handleSubmit} initialValues={initialValues}>
          {({ isSubmittimg }) => (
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
                  onClick={() => onOpenChange(false)}
                >
                  Cancel
                </Button>

                <Button type="submit">Create workspace</Button>
              </DialogFooter>
            </Form>
          )}
        </Formik>
      </DialogContent>
    </Dialog>
  );
};

export default CreateWorkspaceDialog;
