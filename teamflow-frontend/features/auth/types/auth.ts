export type User = {
  id: string;
  name: string;
  email: string;
  createdAt: string;
};

export type LoginPayload = {
  email: string;
  password: string;
};

type AuthState = {
  user: User | null;
  isAuthenticated: boolean;
  isLoading: boolean;
};

export type AuthResponse = {
  success: boolean;
  message: string;
  data: {
    user: User;
    accessToken: string;
  };
};

export type AuthContextType = {
    user: User | null;
    isAuthenticated: boolean;
    isLoading: boolean;
    login: (payload: LoginPayload) => Promise<void>;
    logout: () => Promise<void>;
    refreshUser: () => Promise<void>;
}

export type CurrentUserResponse = {
  success: boolean;
  message: string;
  data: {
    user: User;
  };
};

export type AuthenticatedUser = {
  user: User;
  accessToken: string;
};

export type RefreshTokenResponse = {
  success: boolean;
  message: string;
  data: {
    accessToken: string;
  };
};

export type LogoutResponse = {
  success: boolean;
  message: string;
  data: Record<string, never>;
};
