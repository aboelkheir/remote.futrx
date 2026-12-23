// "" is a registered non-admin; their access comes from custom roles.
export type UserRole = "admin" | "";

export interface User {
  disabled?: boolean;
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
  personal?: boolean;
  duplicate?: boolean;
  shared?: boolean;
}
export interface HarnessAssignments {
  revision: number;
  accounts: HarnessAssignment[];
}

export interface NvidiaKey {
  provider: string;
  baseUrl: string;
  multi: number;
  shares?: string[];
  count: number;
  id: string;
  label: string;
  disabled: boolean;
}
export interface NvidiaEdit {
  provider?: string;
  baseUrl?: string;
  multi?: number;
  shares?: string[];
  action:
    "edit" | "test" | "list" | "add" | "disable" | "enable" | "up" | "remove";
  id?: string;
  label?: string;
  key?: string;
}
