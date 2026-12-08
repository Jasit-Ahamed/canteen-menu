import type { Role } from "../packages/rbac";

const SESSION_KEY = "canteen_session";
const TOKEN_KEY   = "token";
const LEGACY_TOKEN_KEY = "canteen_token";

export interface Session {
  role: Role;
  token: string;
}

const VALID_ROLES: Role[] = ["admin", "student"];

const isExpiredJwt = (token: string): boolean => {
  try {
    const parts = token.split(".");
    if (parts.length !== 3) return false;
    const payload = JSON.parse(atob(parts[1].replace(/-/g, "+").replace(/_/g, "/")));
    return typeof payload.exp === "number" && payload.exp * 1000 <= Date.now();
  } catch {
    return false;
  }
};

export const sessionStore = {
  save(session: Session): void {
    const token = typeof session.token === "string" ? session.token.trim() : "";
    if (!token) {
      throw new Error("Authentication required. The server did not issue a valid token.");
    }

    localStorage.setItem(SESSION_KEY, session.role);
    localStorage.setItem(TOKEN_KEY, token);
    localStorage.removeItem(LEGACY_TOKEN_KEY);
  },

  clear(): void {
    localStorage.removeItem(SESSION_KEY);
    localStorage.removeItem(TOKEN_KEY);
    localStorage.removeItem(LEGACY_TOKEN_KEY);
  },

  getRole(): Role | null {
    if (!sessionStore.getToken()) return null;

    const stored = localStorage.getItem(SESSION_KEY);
    return stored && VALID_ROLES.includes(stored as Role)
      ? (stored as Role)
      : null;
  },

  getToken(): string | null {
    const raw =
      localStorage.getItem(TOKEN_KEY)?.trim() ||
      localStorage.getItem(LEGACY_TOKEN_KEY)?.trim() ||
      "";
    if (!raw || isExpiredJwt(raw)) {
      sessionStore.clear();
      return null;
    }
    if (!localStorage.getItem(TOKEN_KEY) && localStorage.getItem(LEGACY_TOKEN_KEY)) {
      localStorage.setItem(TOKEN_KEY, raw);
      localStorage.removeItem(LEGACY_TOKEN_KEY);
    }
    return raw;
  },
};
