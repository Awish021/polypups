import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { beforeEach, describe, expect, it } from "vitest";
import { AuthProvider } from "../auth/AuthProvider";
import { AppRoutes } from "./AppRoutes";

const AUTH_STORAGE_KEY = "polypups.auth";

describe("AppRoutes", () => {
  beforeEach(() => {
    localStorage.removeItem(AUTH_STORAGE_KEY);
  });

  it("redirects guests to login when visiting protected dashboard", () => {
    render(
      <AuthProvider>
        <MemoryRouter initialEntries={["/dashboard"]}>
          <AppRoutes />
        </MemoryRouter>
      </AuthProvider>
    );

    expect(screen.getByRole("heading", { name: /sign in to polypups/i })).toBeInTheDocument();
  });

  it("renders dashboard shell for signed-in users", () => {
    localStorage.setItem(
      AUTH_STORAGE_KEY,
      JSON.stringify({
        token: "token-value",
        user: { id: 1, email: "player@polypups.app", role: "user", avatarEmoji: "🐶" }
      })
    );

    render(
      <AuthProvider>
        <MemoryRouter initialEntries={["/dashboard"]}>
          <AppRoutes />
        </MemoryRouter>
      </AuthProvider>
    );

    expect(screen.getByRole("heading", { name: /daily pulse/i })).toBeInTheDocument();
  });

  it("blocks non-admin users from admin route", () => {
    localStorage.setItem(
      AUTH_STORAGE_KEY,
      JSON.stringify({
        token: "token-value",
        user: { id: 2, email: "player@polypups.app", role: "user", avatarEmoji: "🔥" }
      })
    );

    render(
      <AuthProvider>
        <MemoryRouter initialEntries={["/admin"]}>
          <AppRoutes />
        </MemoryRouter>
      </AuthProvider>
    );

    expect(screen.getByRole("heading", { name: /daily pulse/i })).toBeInTheDocument();
    expect(screen.queryByRole("heading", { name: /operator tower/i })).not.toBeInTheDocument();
  });

  it("renders admin shell for admin users", () => {
    localStorage.setItem(
      AUTH_STORAGE_KEY,
      JSON.stringify({
        token: "token-value",
        user: { id: 3, email: "admin@polypups.app", role: "admin", avatarEmoji: "🦾" }
      })
    );

    render(
      <AuthProvider>
        <MemoryRouter initialEntries={["/admin"]}>
          <AppRoutes />
        </MemoryRouter>
      </AuthProvider>
    );

    expect(screen.getByRole("heading", { name: /operator tower/i })).toBeInTheDocument();
  });
});
