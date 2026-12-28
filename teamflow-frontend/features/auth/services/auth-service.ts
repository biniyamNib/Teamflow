import { apiClient, setAccessToken, clearAccessToken } from "@/lib/api/client";
import type { LoginPayload, AuthResponse, AuthenticatedUser, LogoutResponse, User, CurrentUserResponse } from "../types/auth";
import { API_ENDPOINTS } from "@/lib/api/endpoints";
import { refreshAccessToken as refreshToken } from "@/lib/api/client";

export async function login(payload: LoginPayload) : Promise<AuthenticatedUser> {
    const response = await apiClient.post<AuthResponse>(API_ENDPOINTS.auth.login, payload)
    const accessToken = response.data.data.accessToken;
    setAccessToken(accessToken)
    return { 
        user: response.data.data.user,
        accessToken
    };
}

export async function getCurrentUser(): Promise<User> {
    const response = await apiClient.get<CurrentUserResponse>(API_ENDPOINTS.auth.me)
    return response.data.data.user
}

export async function refreshAccessToken(): Promise<string> {
  return refreshToken();
}

export async function logout(): Promise<void> {
    await apiClient.post<LogoutResponse>(API_ENDPOINTS.auth.logout);
    clearAccessToken();
}