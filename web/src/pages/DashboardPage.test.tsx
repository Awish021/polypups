import { fireEvent, render, screen, within } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { AuthProvider } from "../auth/AuthProvider";
import { DashboardPage } from "./DashboardPage";

const AUTH_STORAGE_KEY = "polypups.auth";

function okJson(payload: unknown): Response {
  return {
    ok: true,
    status: 200,
    json: async () => payload
  } as Response;
}

function renderDashboard() {
  return render(
    <MemoryRouter>
      <AuthProvider>
        <DashboardPage />
      </AuthProvider>
    </MemoryRouter>
  );
}

describe("DashboardPage", () => {
  beforeEach(() => {
    localStorage.setItem(
      AUTH_STORAGE_KEY,
      JSON.stringify({
        token: "token-value",
        user: { id: 99, email: "player@polypups.app", role: "user", avatarEmoji: "🐶" }
      })
    );
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("shows waiting state when there is no active question", async () => {
    const fetchMock = vi.fn();
    fetchMock
      .mockResolvedValueOnce(okJson({ awarded: [] }))
      .mockResolvedValueOnce(okJson({ question: null }))
      .mockResolvedValueOnce(okJson({ leaderboard: [] }))
      .mockResolvedValueOnce(okJson({ badges: [] }));
    vi.stubGlobal("fetch", fetchMock);

    renderDashboard();

    expect(await screen.findByText(/no active question right now/i)).toBeInTheDocument();
    expect(screen.getByText(/admin will activate the next round soon/i)).toBeInTheDocument();
    expect(screen.queryByText(/cannot read properties of undefined/i)).not.toBeInTheDocument();
  });

  it("renders active question controls in blind mode", async () => {
    const fetchMock = vi.fn();
    fetchMock
      .mockResolvedValueOnce(okJson({ awarded: [] }))
      .mockResolvedValueOnce(
        okJson({
          question: {
            id: 41,
            slug: "q-1",
            title: "Which snack wins movie night?",
            description: "Vote what you pick. Bet what everyone picks.",
            status: "active",
            creatorId: 7,
            closesAt: "2099-01-01T00:00:00Z"
          },
          options: [
            { id: 101, position: 1, label: "Popcorn" },
            { id: 102, position: 2, label: "Nachos" }
          ],
          limits: { minBet: 5, maxBet: 100 }
        })
      )
      .mockResolvedValueOnce(okJson({ leaderboard: [{ id: 12, handle: "avery", avatar_emoji: "🔥", coins_balance: 88, streak: 3, badges_count: 2 }] }))
      .mockResolvedValueOnce(okJson({ badges: [{ id: 1, user_id: 99, badge_id: "big-spender", awarded_at: "2026-03-28T00:00:00Z" }] }));
    vi.stubGlobal("fetch", fetchMock);

    renderDashboard();

    expect(await screen.findByRole("heading", { name: /which snack wins movie night/i })).toBeInTheDocument();
    expect(screen.getByText(/blind round active/i)).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /lock move/i })).toBeDisabled();
  });

  it("falls back to safe bet limits when feed omits limits", async () => {
    const fetchMock = vi.fn();
    fetchMock
      .mockResolvedValueOnce(okJson({ awarded: [] }))
      .mockResolvedValueOnce(
        okJson({
          question: {
            id: 41,
            slug: "q-1",
            title: "Which snack wins movie night?",
            description: "Vote what you pick. Bet what everyone picks.",
            status: "active",
            creatorId: 7,
            closesAt: "2099-01-01T00:00:00Z"
          },
          options: [
            { id: 101, position: 1, label: "Popcorn" },
            { id: 102, position: 2, label: "Nachos" }
          ]
        })
      )
      .mockResolvedValueOnce(okJson({ leaderboard: [] }))
      .mockResolvedValueOnce(okJson({ badges: [] }));
    vi.stubGlobal("fetch", fetchMock);

    renderDashboard();

    expect(await screen.findByRole("heading", { name: /which snack wins movie night/i })).toBeInTheDocument();
    const slider = screen.getByRole("slider");
    expect(slider).toHaveAttribute("min", "0");
    expect(slider).toHaveAttribute("max", "0");
    expect(screen.queryByText(/cannot read properties of undefined/i)).not.toBeInTheDocument();
  });

  it("handles null leaderboard and badges payloads", async () => {
    const fetchMock = vi.fn();
    fetchMock
      .mockResolvedValueOnce(okJson({ awarded: null }))
      .mockResolvedValueOnce(
        okJson({
          question: {
            id: 41,
            slug: "q-1",
            title: "Which snack wins movie night?",
            description: "Vote what you pick. Bet what everyone picks.",
            status: "active",
            creatorId: 7,
            closesAt: "2099-01-01T00:00:00Z"
          },
          options: [
            { id: 101, position: 1, label: "Popcorn" },
            { id: 102, position: 2, label: "Nachos" }
          ],
          limits: { minBet: 5, maxBet: 100 }
        })
      )
      .mockResolvedValueOnce(okJson({ leaderboard: null }))
      .mockResolvedValueOnce(okJson({ badges: null }));
    vi.stubGlobal("fetch", fetchMock);

    renderDashboard();

    expect(await screen.findByRole("heading", { name: /which snack wins movie night/i })).toBeInTheDocument();
    expect(screen.getByRole("option", { name: /no snipe/i })).toBeInTheDocument();
    expect(screen.queryByText(/cannot read properties of null/i)).not.toBeInTheDocument();
  });

  it("submits vote, bet, and amount", async () => {
    const fetchMock = vi.fn();
    fetchMock
      .mockResolvedValueOnce(okJson({ awarded: [] }))
      .mockResolvedValueOnce(
        okJson({
          question: {
            id: 41,
            slug: "q-1",
            title: "Will Team Blue win?",
            description: "Blue vs Red.",
            status: "active",
            creatorId: 7,
            closesAt: "2099-01-01T00:00:00Z"
          },
          options: [
            { id: 201, position: 1, label: "Blue" },
            { id: 202, position: 2, label: "Red" }
          ],
          limits: { minBet: 5, maxBet: 50 }
        })
      )
      .mockResolvedValueOnce(okJson({ leaderboard: [] }))
      .mockResolvedValueOnce(okJson({ badges: [] }))
      .mockResolvedValueOnce(okJson({ participation: { id: 1 } }));
    vi.stubGlobal("fetch", fetchMock);

    renderDashboard();

    await screen.findByRole("heading", { name: /will team blue win/i });

    const voteGroup = screen.getByRole("group", { name: /1. your honest vote/i });
    const betGroup = screen.getByRole("group", { name: /2. bet on the crowd/i });
    fireEvent.click(within(voteGroup).getByLabelText("Blue"));
    fireEvent.click(within(betGroup).getByLabelText("Red"));
    fireEvent.change(screen.getByRole("slider"), { target: { value: "25" } });

    const submitButton = screen.getByRole("button", { name: /lock move/i });
    expect(submitButton).toBeEnabled();
    fireEvent.click(submitButton);

    expect(await screen.findByText(/move locked/i)).toBeInTheDocument();

    expect(fetchMock).toHaveBeenCalledTimes(5);
    const [requestUrl, requestInit] = fetchMock.mock.calls[4] as [string, RequestInit];
    expect(requestUrl).toContain("/me/questions/q-1/participation");
    expect(requestInit.method).toBe("POST");
    expect(JSON.parse(String(requestInit.body))).toEqual({
      voteOptionId: 201,
      betOptionId: 202,
      betAmount: 25
    });
  });
});
