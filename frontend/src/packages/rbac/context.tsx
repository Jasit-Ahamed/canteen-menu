import { createContext, useMemo } from "react";
import type { ReactNode } from "react";
import type { Role, Permission, RBACContextValue } from "./types";
import { can, canAny, canAll } from "./permissions";

export const RBACContext = createContext<RBACContextValue>({
  role: null,
  hasPermission: () => false,
  hasAnyPermission: () => false,
  hasAllPermissions: () => false,
});

interface RBACProviderProps {
  role: Role | null;
  children: ReactNode;
}

export const RBACProvider = ({ role, children }: RBACProviderProps) => {
  const value = useMemo<RBACContextValue>(
    () => ({
      role,
      hasPermission: (permission: Permission) => can(role, permission),
      hasAnyPermission: (permissions: Permission[]) => canAny(role, permissions),
      hasAllPermissions: (permissions: Permission[]) => canAll(role, permissions),
    }),
    [role]
  );

  return <RBACContext.Provider value={value}>{children}</RBACContext.Provider>;
};
