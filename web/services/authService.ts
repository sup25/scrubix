import { api } from "@/lib/api";

export interface AuthUser {
  userId: string;
  teamId: string;
  teamName: string;
  role: string;
  email: string;
}

interface LoginInput {
  email: string;
  password: string;
}

interface RegisterInput {
  email: string;
  password: string;
  team_name: string;
}

interface RegisterApiResponse {
  user_id: string;
  team_id: string;
  team_name: string;
  role: string;
  email: string;
}

interface LoginApiResponse {
  user_id: string;
  team_id: string;
  team_name: string;
  role: string;
  email: string;
}

interface MeApiResponse {
  user_id: string;
  team_id: string;
  team_name: string;
  role: string;
  email: string;
}

export const authService = {
  login: async (input: LoginInput): Promise<AuthUser> => {
    const res = await api.post<LoginApiResponse>("/login", input);
    return {
      userId: res.data.user_id,
      teamId: res.data.team_id,
      teamName: res.data.team_name,
      role: res.data.role,
      email: res.data.email,
    };
  },

  register: async (input: RegisterInput): Promise<AuthUser> => {
    const res = await api.post<RegisterApiResponse>("/register", input);
    return {
      userId: res.data.user_id,
      teamId: res.data.team_id,
      teamName: res.data.team_name,
      role: res.data.role,
      email: res.data.email,
    };
  },

  me: async (): Promise<AuthUser> => {
    const res = await api.get<MeApiResponse>("/me");
    return {
      userId: res.data.user_id,
      teamId: res.data.team_id,
      teamName: res.data.team_name,
      role: res.data.role,
      email: res.data.email,
    };
  },

  logout: async (): Promise<void> => {
    await api.post("/logout");
  },
};
