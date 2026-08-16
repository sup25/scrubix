import { api } from "@/lib/api";
import { ChangePasswordInput } from "@/hooks/useSettings";

interface UpdateTeamNameApiResponse {
  team_name: string;
}

export const settingsService = {
  updateTeamName: async (teamName: string): Promise<string> => {
    const res = await api.patch<UpdateTeamNameApiResponse>("/team", {
      team_name: teamName,
    });
    return res.data.team_name;
  },

  changePassword: async (input: ChangePasswordInput): Promise<void> => {
    await api.patch("/me/password", {
      current_password: input.currentPassword,
      new_password: input.newPassword,
    });
  },
};
