import { requestJson } from "@/core/transport/http/apiRequest.ts";
import type {
  User,
  NvidiaKey,
  NvidiaEdit,
  UserRole,
  HarnessAssignments,
} from "@/modules/users/models/user.ts";
import { API_ROUTES } from "@/core/constants/routes.ts";

export const userApi = {
  voice: (method: "GET" | "PUT" | "DELETE", body?: { apiKey: string }) =>
    requestJson<{ configured: boolean }>(method, API_ROUTES.voiceApiKey, body),
  nvidia: (edit: NvidiaEdit, personal: boolean) =>
    requestJson<NvidiaKey[]>(
      "POST",
      personal ? API_ROUTES.users.personalConnections : API_ROUTES.users.nvidia,
      edit,
    ),
  assignments: () =>
    requestJson<HarnessAssignments>("GET", API_ROUTES.users.accounts),
  assign: (email: string, revision: number, keys: string[]) =>
    requestJson<HarnessAssignments>("PUT", API_ROUTES.users.accounts, {
      email,
      revision,
      keys,
    }),
  list: () => requestJson<User[]>("GET", API_ROUTES.users.collection),
  add: (input: { email: string; role: UserRole; password?: string }) =>
    requestJson<User>(
      "POST",
      API_ROUTES.users.collection + (input.password ? "?login=local" : ""),
      input,
    ),
  remove: (email: string) =>
    requestJson<{ ok: boolean }>("DELETE", API_ROUTES.users.item(email)),
  setDisabled: (email: string, disabled: boolean) =>
    requestJson<User>("PUT", API_ROUTES.users.item(email) + "/disabled", {
      disabled,
    }),
  setRole: (email: string, role: UserRole) =>
    requestJson<User>("PUT", API_ROUTES.users.role(email), { role }),
};
