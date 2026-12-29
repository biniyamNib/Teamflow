import { z } from "zod";

// const emptyStringFallback = (value: unknown) => value ?? "";

export const loginSchema = z.object({
  email: z
    .string()
    .min(1, "Email is required.")
    .email("Please enter a valid email address.")
    .max(100, "Email is too long.")
    .toLowerCase(),

  password: z
    .string()
    .min(1, "Password is required.")
    .min(8, "Password must be at least 8 characters."),
});

export type LoginFormValues = z.input<typeof loginSchema>;
