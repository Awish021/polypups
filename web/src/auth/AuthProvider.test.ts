import { describe, expect, it } from "vitest";
import { loadStoredSession } from "./AuthProvider";

describe("loadStoredSession", () => {
  it("returns null when storage is empty", () => {
    expect(loadStoredSession(null)).toBeNull();
  });

  it("returns null for malformed JSON", () => {
    expect(loadStoredSession("{")).toBeNull();
  });

  it("returns null for incomplete payload", () => {
    expect(loadStoredSession(JSON.stringify({ user: { email: "x@example.com" } }))).toBeNull();
  });

  it("returns parsed session for valid payload", () => {
    expect(
      loadStoredSession(
        JSON.stringify({
          token: "token",
          user: { id: 1, email: "x@example.com", role: "user", avatarEmoji: "🐶" }
        })
      )
    ).toEqual({
      token: "token",
      user: { id: 1, email: "x@example.com", role: "user", avatarEmoji: "🐶" }
    });
  });
});
