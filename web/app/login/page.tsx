"use client";

import { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useForm, Controller } from "react-hook-form";
import { ArrowLeft, Mail, Zap } from "lucide-react";
import { useAuth } from "@/lib/AuthContext";
import { authService } from "@/services/authService";
import PasswordInput from "@/components/PasswordInput";
import { getErrorMessage } from "@/lib/getErrorMessage";

interface FormValues {
  email: string;
  password: string;
}

export default function LoginPage() {
  const router = useRouter();
  const { login } = useAuth();
  const [error, setError] = useState("");

  const {
    register,
    control,
    handleSubmit,
    formState: { isSubmitting },
  } = useForm<FormValues>({ defaultValues: { email: "", password: "" } });

  const onSubmit = async (data: FormValues) => {
    setError("");
    try {
      const user = await authService.login(data);
      login(user);
      router.push("/dashboard");
    } catch (err) {
      setError(getErrorMessage(err, "Login failed"));
    }
  };

  return (
    <div className="flex min-h-screen flex-col items-center justify-center bg-gray-50 px-4 py-10">
      <Link
        href="/"
        className="mb-6 flex items-center gap-1.5 text-sm font-medium text-gray-500 hover:text-gray-900"
      >
        <ArrowLeft size={15} />
        Back to home
      </Link>

      <div className="w-full max-w-sm rounded-xl border border-gray-200 bg-white p-8 shadow-sm">
        <Link href="/" className="mb-6 flex items-center justify-center gap-2">
          <div className="flex h-8 w-8 items-center justify-center rounded-md bg-blue-600">
            <Zap size={16} color="white" fill="white" />
          </div>
          <span className="text-base font-semibold tracking-[-0.3px] text-gray-900">
            Scrubix
          </span>
        </Link>

        <h1 className="text-center text-xl font-semibold text-gray-900">
          Log in to your account
        </h1>
        <p className="mt-1 text-center text-sm text-gray-500">
          Welcome back — enter your details to continue.
        </p>

        <form
          onSubmit={handleSubmit(onSubmit)}
          autoComplete="off"
          className="mt-6 space-y-4"
        >
          {error && (
            <div className="rounded-md bg-red-50 px-3 py-2 text-sm text-red-700">
              {error}
            </div>
          )}

          <div>
            <label className="block text-sm font-medium text-gray-700">
              Email
            </label>
            <div className="relative mt-1">
              <Mail
                size={16}
                className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-gray-400"
              />
              <input
                type="email"
                autoComplete="off"
                placeholder="you@company.com"
                className="w-full rounded-md border border-gray-300 py-2 pl-9 pr-3 text-sm focus:border-gray-500 focus:outline-none focus:ring-1 focus:ring-gray-300"
                {...register("email", { required: true })}
              />
            </div>
          </div>

          <Controller
            name="password"
            control={control}
            rules={{ required: true }}
            render={({ field }) => (
              <PasswordInput
                label="Password"
                value={field.value}
                onChange={field.onChange}
                autoComplete="current-password"
              />
            )}
          />

          <button
            type="submit"
            disabled={isSubmitting}
            className="w-full rounded-md bg-gray-900 py-2.5 text-sm font-medium text-white transition-colors hover:bg-gray-800 disabled:opacity-50"
          >
            {isSubmitting ? "Logging in..." : "Log in"}
          </button>
        </form>

        <p className="mt-6 text-center text-sm text-gray-500">
          Don&apos;t have an account?{" "}
          <Link
            href="/register"
            className="font-medium text-gray-900 underline"
          >
            Register
          </Link>
        </p>
      </div>
    </div>
  );
}
