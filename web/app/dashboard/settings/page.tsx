"use client";

import { useEffect } from "react";
import { useForm, Controller } from "react-hook-form";
import { useAuth } from "@/lib/AuthContext";
import { useSettings } from "@/hooks/useSettings";
import PasswordInput from "@/components/PasswordInput";
import Alert from "@/components/feedback/Alert";

interface TeamFormValues {
  teamName: string;
}

interface PasswordFormValues {
  currentPassword: string;
  newPassword: string;
  confirmNewPassword: string;
}

export default function SettingsPage() {
  const { user } = useAuth();
  const {
    updateTeamName,
    updatingTeamName,
    teamNameUpdated,
    teamNameError,
    resetTeamNameStatus,
    changePassword,
    changingPassword,
    passwordChanged,
    passwordError,
    resetPasswordStatus,
  } = useSettings();

  const teamForm = useForm<TeamFormValues>({
    defaultValues: { teamName: user?.teamName ?? "" },
  });

  useEffect(() => {
    if (user?.teamName) {
      teamForm.reset({ teamName: user.teamName });
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [user?.teamName]);

  const onSubmitTeamName = async (data: TeamFormValues) => {
    resetTeamNameStatus();
    if (!data.teamName.trim() || data.teamName === user?.teamName) return;
    await updateTeamName(data.teamName.trim());
  };

  const passwordForm = useForm<PasswordFormValues>({
    defaultValues: {
      currentPassword: "",
      newPassword: "",
      confirmNewPassword: "",
    },
  });

  const onSubmitPassword = async (data: PasswordFormValues) => {
    resetPasswordStatus();
    await changePassword({
      currentPassword: data.currentPassword,
      newPassword: data.newPassword,
    });
    passwordForm.reset();
  };

  const passwordFormError =
    passwordForm.formState.errors.confirmNewPassword?.message || passwordError;

  return (
    <div>
      <div className="mb-8">
        <h1 className="mb-1 text-[22px] font-semibold tracking-[-0.4px]">
          Settings
        </h1>
        <p className="text-sm text-muted-foreground">
          Account and team configuration
        </p>
      </div>

      <div className="flex max-w-[560px] flex-col gap-4">
        {/* Account */}
        <div className="rounded-lg border bg-card px-6 py-5">
          <div className="mb-4 font-medium">Account</div>
          <div className="flex flex-col gap-3">
            <div>
              <div className="mb-1 text-xs text-muted-foreground">Email</div>
              <div className="text-sm">{user?.email ?? "—"}</div>
            </div>
            <div>
              <div className="mb-1 text-xs text-muted-foreground">Role</div>
              <div className="text-sm capitalize">{user?.role ?? "—"}</div>
            </div>
          </div>
        </div>

        {/* Team */}
        <div className="rounded-lg border bg-card px-6 py-5">
          <div className="mb-4 font-medium">Team</div>

          {teamNameUpdated && (
            <div className="mb-3">
              <Alert variant="success" message="Team name updated." />
            </div>
          )}
          {teamNameError && (
            <div className="mb-3">
              <Alert variant="error" message={teamNameError} />
            </div>
          )}

          <form
            onSubmit={teamForm.handleSubmit(onSubmitTeamName)}
            className="flex flex-col gap-3"
          >
            <div>
              <label className="mb-1 block text-xs text-muted-foreground">
                Team name
              </label>
              <Controller
                name="teamName"
                control={teamForm.control}
                rules={{ required: true }}
                render={({ field }) => (
                  <input
                    {...field}
                    type="text"
                    className="h-9 w-full rounded-md border bg-background px-3 text-sm outline-none focus:ring-2 focus:ring-blue-500/20"
                  />
                )}
              />
            </div>
            <button
              type="submit"
              disabled={updatingTeamName}
              className="self-start h-9 rounded-md bg-blue-600 px-4 text-sm font-medium text-white transition-colors hover:bg-blue-700 disabled:opacity-50"
            >
              {updatingTeamName ? "Saving..." : "Save changes"}
            </button>
          </form>
        </div>

        {/* Security */}
        <div className="rounded-lg border bg-card px-6 py-5">
          <div className="mb-2 font-medium">Security</div>
          <p className="mb-4 text-sm text-muted-foreground">
            Your session is secured via an httpOnly cookie managed by the
            server. It cannot be accessed by JavaScript. Log out to end your
            session.
          </p>

          {passwordChanged && (
            <div className="mb-3">
              <Alert variant="success" message="Password updated." />
            </div>
          )}
          {passwordFormError && (
            <div className="mb-3">
              <Alert variant="error" message={passwordFormError} />
            </div>
          )}

          <form
            onSubmit={passwordForm.handleSubmit(onSubmitPassword)}
            autoComplete="off"
            className="flex flex-col gap-3"
          >
            <Controller
              name="currentPassword"
              control={passwordForm.control}
              rules={{ required: true }}
              render={({ field }) => (
                <PasswordInput
                  label="Current password"
                  value={field.value}
                  onChange={field.onChange}
                  autoComplete="current-password"
                />
              )}
            />

            <Controller
              name="newPassword"
              control={passwordForm.control}
              rules={{ required: true, minLength: 8 }}
              render={({ field }) => (
                <PasswordInput
                  label="New password"
                  value={field.value}
                  onChange={field.onChange}
                  minLength={8}
                  placeholder="At least 8 characters"
                />
              )}
            />

            <Controller
              name="confirmNewPassword"
              control={passwordForm.control}
              rules={{
                required: true,
                validate: (value) =>
                  value === passwordForm.getValues("newPassword") ||
                  "Passwords do not match",
              }}
              render={({ field }) => (
                <PasswordInput
                  label="Confirm new password"
                  value={field.value}
                  onChange={field.onChange}
                  minLength={8}
                  placeholder="Re-enter new password"
                />
              )}
            />

            <button
              type="submit"
              disabled={changingPassword}
              className="self-start h-9 rounded-md bg-blue-600 px-4 text-sm font-medium text-white transition-colors hover:bg-blue-700 disabled:opacity-50"
            >
              {changingPassword ? "Updating..." : "Update password"}
            </button>
          </form>
        </div>
      </div>
    </div>
  );
}
