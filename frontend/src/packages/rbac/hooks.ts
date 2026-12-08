import { useContext } from "react";
import { RBACContext } from "./context";
import type { Permission } from "./types";

export const useRBAC = () => useContext(RBACContext);

export const useRole = () => useContext(RBACContext).role;

export const usePermission = (permission: Permission): boolean =>
  useContext(RBACContext).hasPermission(permission);

export const useAnyPermission = (permissions: Permission[]): boolean =>
  useContext(RBACContext).hasAnyPermission(permissions);
