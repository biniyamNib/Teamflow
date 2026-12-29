"use client";

import { Formik, Form } from "formik";
import type { FormikHelpers } from "formik";
import { FormikInput } from "@/components/formik/input";
import { useAuth } from "../hooks/use-auth";
import { loginSchema, type LoginFormValues } from "../schemas/login-schema";
import { Button } from "@/components/ui/button";
import { useRouter } from "next/navigation";
import axios from "axios";
import { useEffect } from "react";

const initialValues: LoginFormValues = {
  email: "",
  password: "",
};

function validateLogin(values: LoginFormValues) {
  const result = loginSchema.safeParse(values);
  if (result.success) {
    return {};
  }
  return result.error.issues.reduce(
    (errors, issue) => {
      const fieldName = issue.path[0] as keyof LoginFormValues;

      if (!errors[fieldName]) {
        errors[fieldName] = issue.message;
      }

      return errors;
    },
    {} as Partial<Record<keyof LoginFormValues, string>>,
  );
}

const LoginForm = () => {
  const router = useRouter();
  const { login, isAuthenticated, isLoading } = useAuth();
  useEffect(() => {
    if (!isLoading && isAuthenticated) {
      router.replace("/dashboard");
    }
  }, [isAuthenticated, isLoading, router]);
  const handleSubmit = async (
    values: LoginFormValues,
    helpers: FormikHelpers<LoginFormValues>,
  ) => {
    try {
      helpers.setStatus(undefined);
      await login(values);
    } catch (error) {
      if (axios.isAxiosError(error)) {
        helpers.setStatus(
          error.response?.data?.message ??
            "Invalid email or password. Please try again.",
        );
      } else {
        helpers.setStatus("Something went wrong. Please try again.");
      }
    }
  };
  if (isLoading || isAuthenticated) {
    return (
      <div className="flex justify-center py-8">
        <p className="text-sm text-muted-foreground">
          Checking authentication...
        </p>
      </div>
    );
  }
  return (
    <Formik<LoginFormValues>
      initialValues={initialValues}
      onSubmit={handleSubmit}
      validate={validateLogin}
    >
      {({ isSubmitting, status }) => (
        <Form className="flex flex-col gap-5">
          <FormikInput
            name="email"
            label="Email"
            type="email"
            placeholder="Enter your email"
            autoComplete="email"
          />
          <FormikInput
            name="password"
            label="Password"
            type="password"
            placeholder="Enter your password"
            autoComplete="current-password"
          />
          {status && (
            <p role="alert" className="text-sm text-destructive">
              {status}
            </p>
          )}
          <Button type="submit" disabled={isSubmitting} className="w-full">
            {isSubmitting ? "Logging in..." : "Login"}
          </Button>
        </Form>
      )}
    </Formik>
  );
};

export default LoginForm;
