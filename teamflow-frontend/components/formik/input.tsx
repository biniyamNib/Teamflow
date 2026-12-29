
"use client";

import { useField } from "formik";
import type { InputHTMLAttributes } from "react";

import { Input } from "../ui/input";
import { Label } from "../ui/label";

type FormikInputProps = Omit<
  InputHTMLAttributes<HTMLInputElement>,
  "name"
> & {
  name: string;
  label: string;
};

function FormikInput({
  label,
  name,
  id,
  ...props
}: FormikInputProps) {
  const [field, meta] = useField(name);

  const inputId = id ?? name;
  const hasError = Boolean(meta.touched && meta.error);

  return (
    <div className="flex flex-col gap-2">
      <Label htmlFor={inputId}>
        {label}
      </Label>

      <Input
        {...props}
        {...field}
        id={inputId}
        aria-invalid={hasError}
        aria-describedby={hasError ? `${inputId}-error` : undefined}
      />

      {hasError && (
        <p
          id={`${inputId}-error`}
          className="text-sm text-destructive"
        >
          {meta.error}
        </p>
      )}
    </div>
  );
}

export { FormikInput };
