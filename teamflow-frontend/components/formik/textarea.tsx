import { TextareaHTMLAttributes } from "react";
import { Textarea } from "../ui/textarea";
import { Label } from "../ui/label";
import { useField } from "formik";

type FormikTextareaProps = Omit<
  TextareaHTMLAttributes<HTMLTextAreaElement>,
  "name"
> & {
  name: string;
  label: string;
};

function FormikTextarea({ name, label, id, ...props }: FormikTextareaProps) {
  const [field, meta] = useField(name);
  const textareaId = id ?? name;
  const hasError = Boolean(meta.touched && meta.error);

  return (
    <div className="flex flex-col gap-2">
      <Label htmlFor={textareaId}>{label}</Label>

      <Textarea
        {...props}
        {...field}
        id={textareaId}
        aria-invalid={hasError}
        aria-describedby={hasError ? `${textareaId}-error` : undefined}
      />

      {hasError && (
        <p 
        id={`${textareaId}-error`}
        className="text-sm text-destructive">
            {meta.error}
        </p>
      )}
    </div>
  );
}

export { FormikTextarea };
