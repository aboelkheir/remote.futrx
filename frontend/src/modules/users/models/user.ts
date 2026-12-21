// "" is a registered non-admin; their access comes from custom roles.
export type UserRole = "admin" | "";

export interface User {
  email: string;
  role: UserRole;
  addedAt: number;
  addedBy?: string;
}

export interface HarnessAssignment {
  provider: string;
  accountId: string;
  label: string;
  owner?: string;
  duplicate?: boolean;
}
export interface HarnessAssignments {
  revision: number;
  accounts: HarnessAssignment[];
}

export interface NvidiaKey {
  id: string;
  label: string;
  disabled: boolean;
}
export interface NvidiaEdit {
  action: "list" | "add" | "disable" | "enable" | "up" | "remove";
  id?: string;
  label?: string;
  key?: string;
}
