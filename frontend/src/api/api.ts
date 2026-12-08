import axios from "axios";
import { sessionStore } from "./session";

const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL?.trim() || "http://10.102.8.116:8080",
});

api.interceptors.request.use((config) => {
  const url = config.url ?? "";
  const method = (config.method ?? "get").toLowerCase();
  const isAuthEndpoint =
    url.startsWith("/api/login") || url.startsWith("/api/register");
  const requiresAuth =
    url.startsWith("/api/upload") ||
    (url.startsWith("/api/menu") && ["post", "put", "delete"].includes(method));

  const token = isAuthEndpoint ? null : sessionStore.getToken();
  if (requiresAuth && !token) {
    return Promise.reject(
      new axios.AxiosError(
        "Authentication required. Please log in again.",
        "ERR_AUTH_REQUIRED",
        config
      )
    );
  }

  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }

  if (config.data instanceof FormData) {
    config.headers.delete?.("Content-Type");
  } else {
    config.headers["Content-Type"] = "application/json";
  }

  return config;
});

api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (axios.isAxiosError(error) && error.response?.status === 401) {
      sessionStore.clear();
    }
    return Promise.reject(error);
  }
);

export default api;
