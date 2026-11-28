"use client";

import { useState } from "react";
import { SearchableSelect } from "@/components/SearchableSelect";
import { createApiToken, EXPIRY_OPTIONS, grantableRoles } from "@/lib/api-tokens";
import type { ApiTokenRole, CreatedApiToken } from "@/lib/types";

const ROLE_HINT: Record<ApiTokenRole, string> = {
  viewer: "Read-only: list and inspect servers, jobs, deploys and logs.",
  operator: "Also run jobs, trigger or cancel deploys, and start/stop processes.",
  admin: "Everything your account can do through the API.",
};

type Props = { userRole: string; onCreated: (t: CreatedApiToken) => void };

export function CreateTokenForm({ userRole, onCreated }: Props) {
  const roles = grantableRoles(userRole);
  const [name, setName] = useState("");
  const [role, setRole] = useState<ApiTokenRole>("viewer");
  const [expiry, setExpiry] = useState(90);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      onCreated(await createApiToken({ name: name.trim(), role, expires_in_days: expiry }));
      setName("");
    } catch (err) {
      setError((err as Error).message || "Could not create token");
    } finally {
      setBusy(false);
    }
  }

  return (
    <form onSubmit={submit} autoComplete="off">
      <div className="field">
        <label htmlFor="token-name">Name</label>
        <input
          id="token-name"
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder="Cursor on my laptop"
          maxLength={80}
          required
        />
      </div>
      <div className="grid-2">
        <div className="field">
          <label htmlFor="token-role">Access</label>
          <SearchableSelect
            id="token-role"
            value={role}
            onChange={(v) => setRole(v as ApiTokenRole)}
            options={roles.map((r) => ({ value: r, label: r }))}
          />
        </div>
        <div className="field">
          <label htmlFor="token-expiry">Expires</label>
          <SearchableSelect
            id="token-expiry"
            value={String(expiry)}
            onChange={(v) => setExpiry(Number(v))}
            options={EXPIRY_OPTIONS.map((o) => ({ value: String(o.value), label: o.label }))}
          />
        </div>
      </div>
      <p className="field-hint">{ROLE_HINT[role]}</p>
      {error && <div className="form-error" style={{ marginBottom: 14 }}>{error}</div>}
      <button type="submit" className="button" disabled={busy || !name.trim()}>
        {busy ? "Creating…" : "Create token"}
      </button>
    </form>
  );
}
