import axios from "axios";

interface ApiErrorBody {
  error?: string;
  message?: string;
}

// Single place that knows how to unwrap an API error into a displayable
// string, replacing the repeated `(err as any)?.response?.data?.error`
// chains that were scattered across hooks and pages.
export function getErrorMessage(
  error: unknown,
  fallback = "Something went wrong",
): string {
  if (axios.isAxiosError<ApiErrorBody>(error)) {
    return (
      error.response?.data?.error ||
      error.response?.data?.message ||
      error.message ||
      fallback
    );
  }
  if (error instanceof Error) return error.message;
  return fallback;
}
