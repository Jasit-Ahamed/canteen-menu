export type Role = "admin" | "student";

export type Permission =
  | "menu:read"
  | "menu:create"
  | "menu:update"
  | "menu:delete"
  | "menu:search"
  | "menu:weekly"
  | "management:access";

export interface RBACContextValue {
  role: Role | null;
  hasPermission: (permission: Permission) => boolean;
  hasAnyPermission: (permissions: Permission[]) => boolean;
  hasAllPermissions: (permissions: Permission[]) => boolean;
}
