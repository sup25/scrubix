import { render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { describe, it, expect } from "vitest";
import { server } from "@/test/server";
import { AuthProvider, useAuth } from "./AuthContext";

function Probe() {
  const { user, isLoading } = useAuth();
  if (isLoading) return <div>loading</div>;
  return <div>{user ? `logged in as ${user.email}` : "anonymous"}</div>;
}

describe("AuthProvider", () => {
  it("fetches /me on mount and exposes the user once loaded", async () => {
    server.use(
      http.get("*/me", () =>
        HttpResponse.json({
          user_id: "u1",
          team_id: "t1",
          team_name: "Acme",
          role: "admin",
          email: "a@b.com",
        }),
      ),
    );

    render(
      <AuthProvider>
        <Probe />
      </AuthProvider>,
    );

    expect(await screen.findByText("logged in as a@b.com")).toBeInTheDocument();
  });

  it("falls back to anonymous when /me fails", async () => {
    server.use(http.get("*/me", () => HttpResponse.json({}, { status: 401 })));

    render(
      <AuthProvider>
        <Probe />
      </AuthProvider>,
    );

    expect(await screen.findByText("anonymous")).toBeInTheDocument();
  });
});
