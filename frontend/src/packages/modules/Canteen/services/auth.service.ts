import { api } from "../../../../api";
import type { AxiosError } from "axios";
import type { Role } from "../../../rbac";

export interface RegisterPayload {
  full_name: string;
  email: string;
  student_id: string;
  password: string;
}

export interface RegisterResponse {
  id: number;
  full_name: string;
  email: string;
  student_id: string;
}

export interface LoginPayload {
  email: string;
  password: string;
}

export interface LoginResponse {
  token: string;
  role: Role;
}

interface BackendError {
  error: string;
  message: string;
}

const DUPLICATE_CODES = new Set([
  "DUPLICATE_ITEM",
  "DUPLICATE_STUDENT",
  "DUPLICATE_EMAIL",
  "CONFLICT",
]);

// Login API
export const login = async (
  payload: LoginPayload
): Promise<LoginResponse> => {
  try {
    // Backend expects ONLY email and password
    const body = {
      email: payload.email.trim(),
      password: payload.password,
    };

    const response = await api.post<LoginResponse>(
      "/api/login",
      body
    );

    const data = response.data as LoginResponse & {
      access_token?: string;
      authToken?: string;
      data?: { token?: string; access_token?: string; role?: Role };
    };
    const token =
      data?.token ??
      data?.access_token ??
      data?.authToken ??
      data?.data?.token ??
      data?.data?.access_token;
    const role = data?.role ?? data?.data?.role;

    if (!token || typeof token !== "string" || !token.trim()) {
      throw new Error("Login succeeded but the server did not return an authentication token.");
    }

    return {
      token: token.trim(),
      role: (typeof role === "string" ? role.trim().toLowerCase() : role) as Role,
    };
  } catch (err) {
    if (err instanceof Error && !(err as AxiosError).isAxiosError) {
      throw err;
    }
    const axiosErr = err as AxiosError<BackendError>;
    const status = axiosErr.response?.status;
    const errorMsg =
      axiosErr.response?.data?.message || axiosErr.response?.data?.error;

    if (status === 400) {
      throw new Error(errorMsg || "Invalid login request.");
    }

    if (status === 401) {
      throw new Error(errorMsg || "Invalid credentials. Please try again.");
    }

    if (!axiosErr.response) {
      throw new Error(
        "Unable to reach the server. Please try again later."
      );
    }

    throw new Error(errorMsg || "Login failed. Please try again.");
  }
};

// Student Registration API
export const registerStudent = async (
  payload: RegisterPayload
): Promise<RegisterResponse> => {
  try {
    const response = await api.post<RegisterResponse>(
      "/api/register",
      payload
    );

    return response.data;
  } catch (err) {
    const axiosErr = err as AxiosError<BackendError>;
    const data = axiosErr.response?.data;
    const status = axiosErr.response?.status;
    const errorMsg = data?.message || data?.error;
    const code = data?.error ?? "";

    if (DUPLICATE_CODES.has(code) || status === 409) {
      throw new Error(
        "An account with this email or student ID already exists."
      );
    }

    if (errorMsg) {
      throw new Error(errorMsg);
    }

    if (!axiosErr.response) {
      throw new Error(
        "Unable to reach the server. Please try again later."
      );
    }

    throw new Error("Registration failed. Please try again.");
  }
};
