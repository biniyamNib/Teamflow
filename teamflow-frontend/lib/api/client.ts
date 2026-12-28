import { RefreshTokenResponse } from "@/features/auth/types/auth";
import axios from "axios";
import type { InternalAxiosRequestConfig } from "axios";
import { API_ENDPOINTS } from "./endpoints";

type CustomRequestConfig = InternalAxiosRequestConfig & {
  _retry?: boolean;
};

let accessToken: string | null = null;
let refreshPromise: Promise<string> | null = null;

function getApiBaseUrl(): string {
  const baseUrl = process.env.NEXT_PUBLIC_API_URL;
  if (!baseUrl) {
    throw new Error("NEXT_PUBLIC_API_URL is not configured.");
  }

  return baseUrl;
}

const API_BASE_URL = getApiBaseUrl();

export const apiClient = axios.create({
  baseURL: API_BASE_URL,
  timeout: 15_000,
  withCredentials: true,
  headers: {
    Accept: "application/json",
  },
});

export const refreshClient = axios.create({
  baseURL: API_BASE_URL,
  timeout: 15_000,
  withCredentials: true,
  headers: {
    Accept: "application/json",
  }, 
});

export function setAccessToken(token: string) {
  accessToken = token;
}

export function clearAccessToken() {
  accessToken = null;
}

export async function refreshAccessToken(): Promise<string> {
  if(refreshPromise) {
    return refreshPromise;
  }

  refreshPromise = (async () => {
    try {
      const response = await refreshClient.post<RefreshTokenResponse>(
            API_ENDPOINTS.auth.refresh,
          );
      const newAccessToken = response.data.data.accessToken;

      setAccessToken(newAccessToken);

      return newAccessToken;
    }
    catch (error) {
      clearAccessToken();
      throw error;
    }
  })().finally(() => {
      refreshPromise = null;
  });

  return refreshPromise;
}

apiClient.interceptors.request.use((config: InternalAxiosRequestConfig) => {
  if (accessToken) {
    config.headers.set("Authorization", `Bearer ${accessToken}`);
  }
  config.headers.set("Content-Type", "application/json");
  return config;
});

function isAuthEndpoint(url?: string): boolean {
  if (!url) return false;

  const authEndpoints = Object.values(API_ENDPOINTS.auth);

  return authEndpoints.some((endpoint) => {
    return url.split("?")[0].endsWith(endpoint);
  });
}

apiClient.interceptors.response.use(
  (response) => response,
  async (error) => {
    if (error.response?.status !== 401) {
      return Promise.reject(error);
    }

    const originalRequest = error.config as CustomRequestConfig | undefined;

    if (
      !originalRequest ||
      originalRequest._retry ||
      isAuthEndpoint(originalRequest.url)
    ) {
      return Promise.reject(error);
    }

    originalRequest._retry = true;

    try {
      await refreshAccessToken();

      return apiClient(originalRequest);
    } catch (refreshError) {
      clearAccessToken();
      return Promise.reject(refreshError);
    }
  }
);