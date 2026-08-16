import { http, HttpResponse } from "msw";
import { describe, it, expect } from "vitest";
import { server } from "@/test/server";
import { authService } from "./authService";

describe("authService.login", () => {
  it("maps the snake_case API response to a camelCase AuthUser", async () => {
    server.use(
      http.post("*/login", () =>
        HttpResponse.json({
          user_id: "u1",
          team_id: "t1",
          team_name: "Acme Inc",
          role: "admin",
          email: "a@b.com",
        }),
      ),
    );

    const user = await authService.login({
      email: "a@b.com",
      password: "secret",
    });

    expect(user).toEqual({
      userId: "u1",
      teamId: "t1",
      teamName: "Acme Inc",
      role: "admin",
      email: "a@b.com",
    });
  });
});
