import type { ReactNode } from "react";
import { useRBAC } from "./hooks";
import type { Permission, Role } from "./types";

interface PermissionGuardProps {
  permission: Permission;
  children: ReactNode;
  fallback?: ReactNode;
}

export const PermissionGuard = ({
  permission,
  children,
  fallback = null,
}: PermissionGuardProps) => {
  const { hasPermission } = useRBAC();
  return hasPermission(permission) ? <>{children}</> : <>{fallback}</>;
};

interface RoleGuardProps {
  role: Role | Role[];
  children: ReactNode;
  fallback?: ReactNode;
}

export const RoleGuard = ({
  role,
  children,
  fallback = null,
}: RoleGuardProps) => {
  const { role: currentRole } = useRBAC();
  const allowed = Array.isArray(role) ? role.includes(currentRole as Role) : currentRole === role;
  return allowed ? <>{children}</> : <>{fallback}</>;
};
