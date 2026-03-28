import React, { createContext, useCallback, useContext, useMemo, useState } from "react";
import * as api from "../api/client";
import type { AuthSession } from "./types";

const AUTH_STORAGE_KEY = "polypups.auth";

interface AuthContextValue {
  session: AuthSession | null;
  login: (email: string, password: string) => Promise<void>;
  signup: (email: string, password: string, avatarEmoji: string) => Promise<void>;
  logout: () => void;
}

const AuthContext = createContext<AuthContextValue | undefined>(undefined);

export function loadStoredSession(storageValue: string | null): AuthSession | null {
  if (!storageValue) {
    return null;
  }

  try {
    const parsed = JSON.parse(storageValue) as AuthSession;
    if (!parsed?.token || !parsed?.user?.email || !parsed?.user?.role) {
      return null;
    }
    return parsed;
  } catch {
    return null;
  }
}

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [session, setSession] = useState<AuthSession | null>(() => loadStoredSession(localStorage.getItem(AUTH_STORAGE_KEY)));

  const persistSession = useCallback((nextSession: AuthSession | null) => {
    setSession(nextSession);
    if (!nextSession) {
      localStorage.removeItem(AUTH_STORAGE_KEY);
      return;
    }
    localStorage.setItem(AUTH_STORAGE_KEY, JSON.stringify(nextSession));
  }, []);

  const handleLogin = useCallback(async (email: string, password: string) => {
    const nextSession = await api.login({ email, password });
    persistSession(nextSession);
  }, [persistSession]);

  const handleSignup = useCallback(
    async (email: string, password: string, avatarEmoji: string) => {
      const nextSession = await api.signup({ email, password, avatarEmoji });
      persistSession(nextSession);
    },
    [persistSession]
  );

  const value = useMemo(
    () => ({
      session,
      login: handleLogin,
      signup: handleSignup,
      logout: () => persistSession(null)
    }),
    [handleLogin, handleSignup, persistSession, session]
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const value = useContext(AuthContext);
  if (!value) {
    throw new Error("useAuth must be used within AuthProvider");
  }
  return value;
}
