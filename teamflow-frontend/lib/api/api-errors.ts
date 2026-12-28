import axios from "axios";

export type ApiErrorBody = {
  success?: boolean;
  message?: string;
};

export function getApiErrorMessage(
  error: unknown,
  fallback = "Something went wrong. Please try again.",
) {
  if (axios.isAxiosError(error)) {
    const responseData = error.response?.data;
    if (responseData && typeof responseData === "object") {
      if (
        typeof responseData === "object" &&
        typeof responseData.message === "string"
      ) {
        return responseData.message;
      }
    }

    return fallback;
  }

  if (error instanceof Error) {
    return error.message;
  }

  return fallback;
}
