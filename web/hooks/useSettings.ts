import { useMutation } from "@tanstack/react-query";
import { settingsService } from "@/services/settingsService";
import { getErrorMessage } from "@/lib/getErrorMessage";
import { useAuth } from "@/lib/AuthContext";

export interface ChangePasswordInput {
  currentPassword: string;
  newPassword: string;
}

export function useSettings() {
  const { user, login } = useAuth();

  const updateTeamNameMutation = useMutation({
    mutationFn: settingsService.updateTeamName,
    onSuccess: (teamName) => {
      if (user) login({ ...user, teamName });
    },
  });

  const changePasswordMutation = useMutation({
    mutationFn: settingsService.changePassword,
  });

  return {
    updateTeamName: updateTeamNameMutation.mutateAsync,
    updatingTeamName: updateTeamNameMutation.isPending,
    teamNameUpdated: updateTeamNameMutation.isSuccess,
    teamNameError: updateTeamNameMutation.error
      ? getErrorMessage(updateTeamNameMutation.error)
      : "",
    resetTeamNameStatus: updateTeamNameMutation.reset,

    changePassword: changePasswordMutation.mutateAsync,
    changingPassword: changePasswordMutation.isPending,
    passwordChanged: changePasswordMutation.isSuccess,
    passwordError: changePasswordMutation.error
      ? getErrorMessage(changePasswordMutation.error)
      : "",
    resetPasswordStatus: changePasswordMutation.reset,
  };
}
