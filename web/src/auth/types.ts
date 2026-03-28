export type UserRole = "user" | "admin";

export interface AuthUser {
  id: number;
  email: string;
  role: UserRole;
  avatarEmoji: string;
}

export interface AuthSession {
  token: string;
  user: AuthUser;
}
