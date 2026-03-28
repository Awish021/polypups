import type { AuthSession } from "../auth/types";

export interface LoginPayload {
  email: string;
  password: string;
}

export interface SignupPayload extends LoginPayload {
  avatarEmoji: string;
}

export interface LeaderboardEntry {
  id: number;
  handle: string;
  avatar_emoji: string;
  coins_balance: number;
  streak: number;
  badges_count: number;
}

export interface AdminUser {
  id: number;
  email: string;
  role: string;
  avatarEmoji: string;
  createdAt: string;
}

export interface QuestionOption {
  id: number;
  position: number;
  label: string;
}

export interface QuestionSummary {
  id: number;
  slug: string;
  title: string;
  description: string;
  status: string;
  creatorId: number;
  closesAt?: string;
  resolvedAt?: string;
  winningOptionId?: number;
  totalBetCoins: number;
  creatorFeeCoins: number;
  netPoolCoins: number;
  createdAt: string;
  updatedAt: string;
}

export interface RevealParticipant {
  userId: number;
  handle: string;
  avatarEmoji: string;
  voteOptionId: number;
  betOptionId: number;
  betAmount: number;
  payoutCoins: number;
  wonBet: boolean;
  successfulSnipe: boolean;
}

export interface QuestionRevealResponse {
  question: QuestionSummary;
  options: QuestionOption[];
  winningOptionId: number;
  participants: RevealParticipant[];
}

export interface AdminQuestionCreatePayload {
  slug: string;
  title: string;
  description: string;
  options: string[];
}

export interface AdminSettings {
  default_question_duration_minutes: number;
  min_bet: number;
  max_bet: number;
  creator_fee_percent: number;
  daily_allowance: number;
}

export interface AdminSettingsPayload {
  defaultQuestionDurationMinutes: number;
  minBet: number;
  maxBet: number;
  creatorFeePercent: number;
  dailyAllowance: number;
}

export interface BadgeAward {
  id: number;
  user_id: number;
  badge_id: string;
  awarded_at: string;
}

export interface FeedQuestion {
  id: number;
  slug: string;
  title: string;
  description: string;
  status: string;
  creatorId: number;
  closesAt?: string;
}

export interface FeedOption {
  id: number;
  position: number;
  label: string;
}

export interface FeedLimits {
  minBet: number;
  maxBet: number;
}

export interface ActiveFeedResponse {
  question: FeedQuestion | null;
  options: FeedOption[];
  limits: FeedLimits;
}

interface RawActiveFeedResponse {
  question?: FeedQuestion | null;
  options?: FeedOption[];
  limits?: Partial<FeedLimits> | null;
}

function normalizeActiveFeedResponse(response: RawActiveFeedResponse): ActiveFeedResponse {
  const minBet = Number(response.limits?.minBet);
  const maxBet = Number(response.limits?.maxBet);
  const safeMinBet = Number.isFinite(minBet) ? minBet : 0;
  const safeMaxBet = Number.isFinite(maxBet) ? maxBet : safeMinBet;

  return {
    question: response.question ?? null,
    options: Array.isArray(response.options) ? response.options : [],
    limits: {
      minBet: safeMinBet,
      maxBet: safeMaxBet
    }
  };
}

export interface ParticipationPayload {
  voteOptionId: number;
  betOptionId: number;
  betAmount: number;
  snipeTargetUserId?: number;
  snipeOptionId?: number;
}

const DEFAULT_API_BASE = "/api";

function baseUrl(): string {
  return (import.meta.env.VITE_API_URL as string | undefined)?.replace(/\/$/, "") || DEFAULT_API_BASE;
}

function authHeader(token: string): Record<string, string> {
  return { Authorization: `Bearer ${token}` };
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  headers.set("Content-Type", "application/json");

  const response = await fetch(`${baseUrl()}${path}`, {
    ...init,
    headers
  });

  if (!response.ok) {
    const payload = (await response.json().catch(() => null)) as { error?: string } | null;
    throw new Error(payload?.error ?? `Request failed (${response.status})`);
  }

  return (await response.json()) as T;
}

export async function login(payload: LoginPayload): Promise<AuthSession> {
  const response = await request<{ user: AuthSession["user"]; token: string }>("/auth/login", {
    method: "POST",
    body: JSON.stringify(payload)
  });
  return response;
}

export async function signup(payload: SignupPayload): Promise<AuthSession> {
  const response = await request<{ user: AuthSession["user"]; token: string }>("/auth/register", {
    method: "POST",
    body: JSON.stringify(payload)
  });
  return response;
}

export async function fetchLeaderboard(token: string): Promise<LeaderboardEntry[]> {
  const response = await request<{ leaderboard: LeaderboardEntry[] }>("/leaderboard", {
    headers: authHeader(token)
  });
  return Array.isArray(response.leaderboard) ? response.leaderboard : [];
}

export async function fetchAdminUsers(token: string): Promise<AdminUser[]> {
  const response = await request<{ users: AdminUser[] }>("/admin/users", {
    headers: authHeader(token)
  });
  return response.users;
}

export async function fetchActiveFeed(token: string): Promise<ActiveFeedResponse> {
  const response = await request<RawActiveFeedResponse>("/me/feed", {
    headers: authHeader(token)
  });
  return normalizeActiveFeedResponse(response);
}

export async function submitParticipation(token: string, slug: string, payload: ParticipationPayload): Promise<void> {
  await request<{ participation: unknown }>(`/me/questions/${slug}/participation`, {
    method: "POST",
    headers: authHeader(token),
    body: JSON.stringify(payload)
  });
}

export function buildShareQuestionUrl(slug: string): string {
  const apiBase = baseUrl();
  const sharePath = `${apiBase}/share/question/${slug}`;
  const origin = typeof window === "undefined" ? "http://localhost" : window.location.origin;
  return new URL(sharePath, origin).toString();
}

export async function fetchQuestionReveal(token: string, slug: string): Promise<QuestionRevealResponse> {
  return request<QuestionRevealResponse>(`/me/questions/${slug}/reveal`, {
    headers: authHeader(token)
  });
}

export async function fetchAdminQuestions(token: string): Promise<QuestionSummary[]> {
  const response = await request<{ questions: QuestionSummary[] }>("/admin/questions", {
    headers: authHeader(token)
  });
  return response.questions;
}

export async function createAdminQuestion(token: string, payload: AdminQuestionCreatePayload): Promise<QuestionSummary> {
  const response = await request<{ question: QuestionSummary }>("/admin/questions", {
    method: "POST",
    headers: authHeader(token),
    body: JSON.stringify(payload)
  });
  return response.question;
}

export async function activateAdminQuestion(token: string, slug: string): Promise<void> {
  await request<{ question: QuestionSummary }>(`/admin/questions/${slug}/activate`, {
    method: "POST",
    headers: authHeader(token)
  });
}

export async function closeAdminQuestion(token: string, slug: string): Promise<void> {
  await request<{ question: QuestionSummary }>(`/admin/questions/${slug}/close`, {
    method: "POST",
    headers: authHeader(token)
  });
}

export async function resolveAdminQuestion(token: string, slug: string): Promise<void> {
  await request<{ resolution: unknown }>(`/admin/questions/${slug}/resolve`, {
    method: "POST",
    headers: authHeader(token)
  });
}

export async function deleteAdminQuestion(token: string, slug: string): Promise<void> {
  await request<unknown>(`/admin/questions/${slug}`, {
    method: "DELETE",
    headers: authHeader(token)
  });
}

export async function fetchAdminSettings(token: string): Promise<AdminSettings> {
  const response = await request<{ settings: AdminSettings }>("/admin/settings", {
    headers: authHeader(token)
  });
  return response.settings;
}

export async function updateAdminSettings(token: string, payload: AdminSettingsPayload): Promise<AdminSettings> {
  const response = await request<{ settings: AdminSettings }>("/admin/settings", {
    method: "PATCH",
    headers: authHeader(token),
    body: JSON.stringify(payload)
  });
  return response.settings;
}

export async function listUserBadges(token: string, userID: number): Promise<BadgeAward[]> {
  const response = await request<{ badges: BadgeAward[] }>(`/badges?user_id=${encodeURIComponent(String(userID))}`, {
    headers: authHeader(token)
  });
  return Array.isArray(response.badges) ? response.badges : [];
}

export async function awardUserBadges(token: string, userID: number): Promise<BadgeAward[]> {
  const response = await request<{ awarded: BadgeAward[] }>(`/badges/award?user_id=${encodeURIComponent(String(userID))}`, {
    method: "POST",
    headers: authHeader(token)
  });
  return Array.isArray(response.awarded) ? response.awarded : [];
}
