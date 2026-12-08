import type { Role, Permission } from "./types";

export const ROLE_PERMISSIONS: Record<Role, ReadonlySet<Permission>> = {
  admin: new Set<Permission>([
    "menu:read",
    "menu:create",
    "menu:update",
    "menu:delete",
    "menu:search",
    "menu:weekly",
    "management:access",
  ]),
  student: new Set<Permission>([
    "menu:read",
    "menu:search",
    "menu:weekly",
  ]),
};

export const can = (role: Role | null, permission: Permission): boolean => {
  if (!role) return false;
  return ROLE_PERMISSIONS[role].has(permission);
};

export const canAny = (role: Role | null, permissions: Permission[]): boolean =>
  permissions.some((p) => can(role, p));

export const canAll = (role: Role | null, permissions: Permission[]): boolean =>
  permissions.every((p) => can(role, p));
