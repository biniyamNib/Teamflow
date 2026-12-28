'use client'

import {
  createContext,
  useCallback,
  useEffect,
  useState,
  type ReactNode,
} from "react";

import type { AuthContextType, LoginPayload, User } from "../types/auth";

import {
  getCurrentUser,
  login as loginService,
  logout as logoutService,
  refreshAccessToken,
} from "../services/auth-service";

type AuthProviderProps = {
  children: ReactNode;
};

export const AuthProviderContext = createContext<
  AuthContextType | undefined
>(undefined);

const AuthProvider = ({ children }: AuthProviderProps) => {
  const [user, setUser] = useState<User | null>(null);
  const [isLoadingUser, setIsLoadingUser] = useState(true);

  const refreshUser = useCallback(async () => {
  try {
    await refreshAccessToken();

    const currentUser = await getCurrentUser();
    setUser(currentUser);
  } catch {
    setUser(null);
  } finally {
    setIsLoadingUser(false);
  }
}, []);

  useEffect(() => {
    void refreshUser();
  }, [refreshUser]);

  const login = useCallback(async (payload: LoginPayload) => {
    const authenticatedUser = await loginService(payload);
    setUser(authenticatedUser.user);
  }, []);

  const logout = useCallback(async () => {
    try {
      await logoutService();
    } finally {
      setUser(null);
    }
  }, []);

  return (
    <AuthProviderContext.Provider
      value={{
        user,
        isAuthenticated: Boolean(user),
        isLoading: isLoadingUser,
        login,
        logout,
        refreshUser,
      }}
    >
      {children}
    </AuthProviderContext.Provider>
  );
};

export default AuthProvider;
