import { useHarnessAssignments } from "@/modules/users/hooks/useHarnessAssignments.ts";
import { AccountSelection } from "@/modules/users/ui/AccountSelection.tsx";
import { useRoleChoice } from "@/modules/users/hooks/useRoleChoice.ts";
import type { RoleChoice } from "@/modules/users/hooks/useRoleChoice.ts";
import { useState } from "preact/hooks";
import type {
  RbacBinding,
  RbacRole,
} from "@/modules/permissions/models/rbac.ts";
import type { User, UserRole } from "@/modules/users/models/user.ts";
import { DEFAULT_USER_ROLE } from "@/modules/users/constants/user-roles.ts";
import { useConfirm } from "@/core/hooks/useConfirm.ts";
import { Modal } from "@/core/ui/Modal.tsx";
import {
  AlertCircle,
  Check,
  ChevronRight,
  Loader,
  Plus,
  X,
} from "@/core/ui/icons.tsx";
import { RoleSelect } from "@/modules/users/ui/RoleSelect.tsx";

interface UsersPanelProps {
  currentEmail: string;
  isAdmin: boolean;
  users: User[] | null;
  loading: boolean;
  error: string | null;
  googleEnabled: boolean;
  customRoles: RbacRole[];
  bindings: RbacBinding[];
  onAdd: (email: string, role: UserRole, password?: string) => Promise<void>;
  onRemove: (email: string) => Promise<void>;
  onDisabled: (email: string, disabled: boolean) => Promise<void>;
  onSetRole: (email: string, role: UserRole) => Promise<void>;
  onBindRole: (email: string, roleId: string) => Promise<void>;
  onUnbindRole: (email: string, roleId: string) => Promise<void>;
}

export function UsersPanel({
  currentEmail,
  isAdmin,
  users,
  loading,
  error,
  googleEnabled,
  customRoles,
  bindings,
  onAdd,
  onRemove,
  onDisabled,
  onSetRole,
  onBindRole,
  onUnbindRole,
}: UsersPanelProps) {
  const confirm = useConfirm();
  const [creating, setCreating] = useState(false);
  const [notice, setNotice] = useState("");

  const removeUser = async (email: string) => {
    await confirm({
      title: "Remove user",
      description: "They lose access immediately.",
      message: `${email} will no longer be able to sign in or reach any shared project.`,
      confirmLabel: "Remove user",
      pendingLabel: "Removing…",
      action: () => onRemove(email),
    });
  };

  if (!isAdmin) {
    return (
      <section class="rounded-card border border-line bg-surface p-4 text-[13px] text-ink-300">
        Users are admin-only. Ask your admin to add or remove people.
      </section>
    );
  }

  return (
    <section class="rounded-card border border-line bg-surface overflow-hidden">
      <header class="px-4 py-4 flex items-center flex-wrap gap-3 border-b border-line">
        <h2 class="flex-1 text-base font-semibold text-ink-50">
          User directory{" "}
          {users && (
            <span class="ml-1 text-sm font-normal tabular-nums text-ink-300">
              ({users.length})
            </span>
          )}
        </h2>
        {loading && <Loader class="w-4 h-4 text-ink-300 animate-spin" />}
        <button
          type="button"
          aria-haspopup="dialog"
          class="btn btn-primary h-10 px-4 gap-2"
          onClick={() => {
            setNotice("");
            setCreating(true);
          }}
        >
          <Plus class="h-4 w-4" />
          Create user
        </button>
      </header>
      {creating && (
        <AddUserForm
          googleEnabled={googleEnabled}
          customRoles={customRoles}
          onAdd={onAdd}
          onBindRole={onBindRole}
          onClose={() => setCreating(false)}
          onCreated={(message) => {
            setNotice(message);
            setCreating(false);
          }}
        />
      )}
      <div class="p-3 space-y-3">
        {error && (
          <div class="flex items-start gap-2.5 rounded-lg border border-accent-red/30 bg-accent-red/[0.08] px-3 py-2.5 text-[13px]">
            <AlertCircle class="w-4 h-4 mt-0.5 flex-none text-accent-red" />
            <div class="text-accent-red break-words">{error}</div>
          </div>
        )}
        {notice && (
          <p class="text-sm text-ink-100" role="status">
            {notice}
          </p>
        )}
        <UserList
          users={users ?? []}
          loading={loading && users == null}
          currentEmail={currentEmail}
          onRemove={removeUser}
          customRoles={customRoles}
          bindings={bindings}
          onDisabled={onDisabled}
          onSetRole={onSetRole}
          onBindRole={onBindRole}
          onUnbindRole={onUnbindRole}
        />
      </div>
    </section>
  );
}

function AddUserForm({
  googleEnabled,
  customRoles,
  onAdd,
  onBindRole,
  onClose,
  onCreated,
}: Pick<
  UsersPanelProps,
  "googleEnabled" | "customRoles" | "onAdd" | "onBindRole"
> & { onClose: () => void; onCreated: (message: string) => void }) {
  const [local, setLocal] = useState(true);
  const [identity, setIdentity] = useState("");
  const [password, setPassword] = useState("");
  const [choice, setChoice] = useState<RoleChoice>({
    kind: "base",
    role: DEFAULT_USER_ROLE,
  });
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");
  function changeMethod(next: boolean) {
    if (next === local) return;
    setLocal(next);
    setIdentity("");
    setPassword("");
    setError("");
  }
  async function submit(event: Event) {
    event.preventDefault();
    if (submitting) return;
    const name = identity.trim().toLowerCase();
    if (local && !/^[a-z0-9][a-z0-9._-]{2,31}$/.test(name)) {
      setError(
        "Enter a 3–32 character username starting with a letter or number.",
      );
      return;
    }
    if (local && Array.from(password).length < 12) {
      setError("Use at least 12 characters for the password.");
      return;
    }
    if (
      !local &&
      (!googleEnabled || !/^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(name))
    ) {
      setError("Enter a valid Google email address.");
      return;
    }
    setSubmitting(true);
    setError("");
    try {
      await onAdd(
        name,
        choice.kind === "base" ? choice.role : DEFAULT_USER_ROLE,
        local ? password : undefined,
      );
    } catch (e) {
      setError((e as Error).message);
      setSubmitting(false);
      return;
    }
    if (choice.kind === "custom") {
      try {
        await onBindRole(local ? name + "@local.invalid" : name, choice.roleId);
      } catch (e) {
        onCreated(
          "Created " +
            name +
            " as a member. Assign the custom role in the directory. " +
            (e as Error).message,
        );
        return;
      }
    }
    onCreated(
      "Created " +
        name +
        ". " +
        (local
          ? "They can sign in with their username and password."
          : "They can sign in with Google."),
    );
  }
  const field =
    "mt-1.5 w-full h-10 px-3 rounded-lg border border-line bg-inset text-sm text-ink-50 focus:border-accent-blue focus:outline-none";
  return (
    <Modal
      open
      titleId="create-user-title"
      title="Create user"
      subtitle="Choose how this user will sign in and what they can access."
      busy={submitting}
      onClose={onClose}
    >
      <form onSubmit={submit} class="space-y-4 text-sm">
        {googleEnabled && (
          <fieldset disabled={submitting}>
            <legend class="mb-2">Sign-in method</legend>
            <div class="flex flex-wrap gap-4">
              <label class="flex items-center gap-2">
                <input
                  type="radio"
                  name="method"
                  checked={local}
                  onChange={() => changeMethod(true)}
                />
                Username and password
              </label>
              <label class="flex items-center gap-2">
                <input
                  type="radio"
                  name="method"
                  checked={!local}
                  onChange={() => changeMethod(false)}
                />
                Google
              </label>
            </div>
          </fieldset>
        )}
        <label class="block">
          {local ? "Username" : "Google email"}
          <input
            key={String(local)}
            required
            disabled={submitting}
            class={field}
            type={local ? "text" : "email"}
            autoComplete="off"
            spellcheck={false}
            autoCapitalize="none"
            placeholder={local ? "e.g. sara" : "sara@example.com"}
            value={identity}
            onInput={(e) => setIdentity(e.currentTarget.value)}
          />
          {local && (
            <span class="block mt-1 text-xs text-ink-300">
              3–32 characters. Use letters, numbers, dots, underscores or
              hyphens.
            </span>
          )}
        </label>
        {local && (
          <label class="block">
            Password
            <input
              type="password"
              required
              disabled={submitting}
              autoComplete="new-password"
              class={field}
              placeholder="At least 12 characters"
              value={password}
              onInput={(e) => setPassword(e.currentTarget.value)}
            />
          </label>
        )}
        <div>
          <div class="mb-1.5">Role</div>
          <RoleSelect
            value={choice}
            disabled={submitting}
            customRoles={customRoles}
            onSelect={setChoice}
            ariaLabel="Role for new user"
            class="h-10 w-full px-3 rounded-lg border border-line bg-inset text-sm"
          />
        </div>
        {error && (
          <p role="alert" class="text-sm text-accent-red">
            {error}
          </p>
        )}
        <div class="flex justify-end gap-2 border-t border-line pt-4">
          <button
            type="button"
            class="btn btn-sm"
            disabled={submitting}
            onClick={onClose}
          >
            Cancel
          </button>
          <button
            type="submit"
            class="btn btn-primary btn-sm"
            disabled={submitting}
          >
            {submitting ? "Creating…" : "Create user"}
          </button>
        </div>
      </form>
    </Modal>
  );
}

function UserList({
  users,
  loading,
  currentEmail,
  customRoles,
  bindings,
  onRemove,
  onDisabled,
  onSetRole,
  onBindRole,
  onUnbindRole,
}: {
  users: User[];
  loading: boolean;
  currentEmail: string;
  customRoles: RbacRole[];
  bindings: RbacBinding[];
  onRemove: (email: string) => Promise<void>;
  onDisabled: (email: string, disabled: boolean) => Promise<void>;
  onSetRole: (email: string, role: UserRole) => Promise<void>;
  onBindRole: (email: string, roleId: string) => Promise<void>;
  onUnbindRole: (email: string, roleId: string) => Promise<void>;
}) {
  const { boundCustomRoles } = useRoleChoice();
  const [selected, setSelected] = useState("");
  const user = users.find((item) => item.email === selected);

  if (loading) {
    return (
      <div class="rounded-md border border-line bg-tint px-3 py-4 text-center text-[12.5px] text-ink-300">
        Loading users…
      </div>
    );
  }
  if (users.length === 0) {
    return (
      <div class="rounded-md border border-line bg-tint px-3 py-2.5 text-[13px] text-ink-300">
        No users yet.
      </div>
    );
  }
  return (
    <div class="divide-y divide-line">
      {users.map((item) => {
        const roles = boundCustomRoles(bindings, customRoles, item.email).map(
          (role) => role.name,
        );
        if (item.role === "admin") roles.unshift("Admin");
        return (
          <button
            key={item.email}
            type="button"
            aria-haspopup="dialog"
            onClick={() => setSelected(item.email)}
            class="w-full flex items-center gap-3 rounded-lg px-3 py-3 text-left hover:bg-tint-strong focus-visible:outline-accent-blue"
          >
            <span
              aria-hidden="true"
              class="grid h-9 w-9 shrink-0 place-items-center rounded-full bg-tint-strong font-semibold text-sm uppercase"
            >
              {item.email[0]}
            </span>
            <span class="min-w-0 flex-1">
              <span class="block truncate text-sm font-medium text-ink-50">
                {displayUser(item.email)}
                {item.email === currentEmail.toLowerCase() ? " (you)" : ""}
              </span>
              <span class="block truncate text-xs text-ink-300 mt-0.5">
                {roles.join(", ") || "Member"}
              </span>
            </span>
            <span
              class={
                item.disabled
                  ? "text-xs text-accent-yellow"
                  : "text-xs text-accent-green"
              }
            >
              {item.disabled ? "Disabled" : "Active"}
            </span>
            <ChevronRight class="w-4 h-4 text-ink-300" />
          </button>
        );
      })}
      {user && (
        <UserDetails
          key={user.email}
          user={user}
          onClose={() => setSelected("")}
          isSelf={user.email === currentEmail.toLowerCase()}
          customRoles={customRoles}
          boundRoles={boundCustomRoles(bindings, customRoles, user.email)}
          onRemove={async () => {
            await onRemove(user.email);
            setSelected("");
          }}
          onDisabled={() => onDisabled(user.email, !user.disabled)}
          onSetRole={(role) => onSetRole(user.email, role)}
          onBindRole={(id) => onBindRole(user.email, id)}
          onUnbindRole={(id) => onUnbindRole(user.email, id)}
        />
      )}
    </div>
  );
}

function displayUser(email: string) {
  return email.endsWith("@local.invalid")
    ? email.slice(0, -"@local.invalid".length)
    : email;
}

function UserDetails({
  onClose,
  user,
  isSelf,
  customRoles,
  boundRoles,
  onRemove,
  onDisabled,
  onSetRole,
  onBindRole,
  onUnbindRole,
}: {
  onClose: () => void;
  user: User;
  isSelf: boolean;
  customRoles: RbacRole[];
  boundRoles: RbacRole[];
  onRemove: () => Promise<void>;
  onDisabled: () => Promise<void>;
  onSetRole: (role: UserRole) => Promise<void>;
  onBindRole: (roleId: string) => Promise<void>;
  onUnbindRole: (roleId: string) => Promise<void>;
}) {
  const { appliesMemberRole } = useRoleChoice();
  const assignments = useHarnessAssignments([user]);

  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<string | null>(null);

  const run = async (action: () => Promise<void>) => {
    setBusy(true);
    setErr(null);
    try {
      await action();
    } catch (e) {
      setErr((e as Error).message);
    } finally {
      setBusy(false);
    }
  };

  const isMember = appliesMemberRole(user, boundRoles, customRoles);

  const changeRole = (next: RoleChoice) => {
    if (next.kind === "custom") {
      // Bind before demoting so a failed bind never strips administrator.
      return run(async () => {
        await onBindRole(next.roleId);
        if (user.role === "admin") await onSetRole("");
      });
    }
    if (next.role === "") {
      // Member is the default: it applies once no other platform role does.
      if (user.role !== "admin" && boundRoles.length === 0) return;
      return run(async () => {
        if (user.role === "admin") await onSetRole("");
        for (const role of boundRoles) await onUnbindRole(role.id);
      });
    }
    if (next.role === user.role) return;
    return run(() => onSetRole(next.role));
  };

  return (
    <Modal
      open
      titleId="user-details-title"
      title="Edit user"
      subtitle={displayUser(user.email)}
      busy={busy || assignments.busy}
      onClose={onClose}
    >
      <div class="space-y-4 text-sm">
        <div class="flex flex-wrap gap-2 items-center">
          <span class="text-ink-300">
            {user.email.endsWith("@local.invalid")
              ? "Local account"
              : "Email account"}
          </span>
          {user.disabled && (
            <span class="text-xs text-accent-yellow">Disabled</span>
          )}
          {user.role === "admin" && (
            <span class="inline-flex items-center h-5 px-1.5 rounded text-[11px] font-medium text-accent-blue bg-accent-blue/[0.14]">
              admin
            </span>
          )}
          {isMember && (
            <span
              class="inline-flex items-center h-5 px-1.5 rounded text-[11px] font-medium text-ink-100 bg-tint-strong"
              title="Default role for users without another role"
            >
              member
            </span>
          )}
          {boundRoles.map((role) => (
            <span
              key={role.id}
              class="inline-flex items-center h-5 pl-1.5 pr-0.5 rounded text-[11px] font-medium text-accent-blue bg-accent-blue/[0.14]"
              title={role.description || role.name}
            >
              {role.name}
              <button
                type="button"
                onClick={() => run(() => onUnbindRole(role.id))}
                disabled={busy}
                class="ml-0.5 h-4 w-4 grid place-items-center rounded hover:bg-tint-strong disabled:opacity-50"
                aria-label={`Unbind ${role.name} from ${user.email}`}
                title="Unbind role"
              >
                <X class="w-3 h-3" />
              </button>
            </span>
          ))}
          {isSelf && (
            <span class="inline-flex items-center h-5 px-1.5 rounded text-[11px] text-accent-green bg-accent-green/[0.10]">
              <Check class="w-3 h-3 mr-1" /> you
            </span>
          )}
        </div>
        <div class="flex gap-3 items-center justify-between">
          <span>Role</span>
          <RoleSelect
            value={
              user.role !== "admin" && boundRoles.length > 0
                ? { kind: "custom", roleId: boundRoles[0].id }
                : { kind: "base", role: user.role }
            }
            customRoles={customRoles}
            boundRoleIds={new Set(boundRoles.map((role) => role.id))}
            disabled={busy || user.disabled}
            onSelect={changeRole}
            ariaLabel={`Role for ${user.email}`}
            title="Change role"
            wrapperClass="w-auto"
            class="h-7 px-1.5 rounded border border-line bg-inset text-[11.5px] text-ink-50 focus:outline-none focus:border-accent-blue/50 disabled:opacity-50"
          />
        </div>
        <div class="border-t border-line pt-4">
          <AccountSelection email={user.email} editor={assignments} />
        </div>
        {err && (
          <p role="alert" class="text-accent-red">
            {err}
          </p>
        )}
        <div class="flex flex-wrap items-center gap-2 border-t border-line pt-4">
          {!isSelf && user.role !== "admin" && (
            <button
              type="button"
              class="btn btn-sm"
              disabled={busy}
              onClick={() => run(onDisabled)}
            >
              {user.disabled ? "Enable user" : "Disable user"}
            </button>
          )}
          {!isSelf && (
            <button
              type="button"
              class="btn btn-sm text-accent-red"
              disabled={busy}
              onClick={() => run(onRemove)}
            >
              Remove user
            </button>
          )}
          <button
            type="button"
            class="btn btn-primary btn-sm ml-auto"
            disabled={busy || assignments.busy}
            onClick={onClose}
          >
            Done
          </button>
        </div>
      </div>
    </Modal>
  );
}
