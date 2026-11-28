// Browser-side calls for personal access tokens (Settings → MCP page).
import type { ApiToken, ApiTokenRole, CreatedApiToken, ListResponse } from "./types";

async function readError(res: Response): Promise<string> {
  const txt = await res.text().catch(() => "");
  try {
    const parsed = JSON.parse(txt) as { error?: { message?: string } };
    if (parsed?.error?.message) return parsed.error.message;
  } catch { /* fall through to raw text */ }
  return txt || `HTTP ${res.status}`;
}

export async function listApiTokens(): Promise<ApiToken[]> {
  const res = await fetch("/api/api-tokens", { cache: "no-store" });
  if (!res.ok) throw new Error(await readError(res));
  return ((await res.json()) as ListResponse<ApiToken>).items;
}

export type CreateApiTokenInput = {
  name: string;
  role: ApiTokenRole;
  expires_in_days: number; // 0 = never
};

export async function createApiToken(input: CreateApiTokenInput): Promise<CreatedApiToken> {
  const res = await fetch("/api/api-tokens", {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: JSON.stringify(input),
  });
  if (!res.ok) throw new Error(await readError(res));
  return (await res.json()) as CreatedApiToken;
}

export async function revokeApiToken(id: string): Promise<void> {
  const res = await fetch(`/api/api-tokens/${encodeURIComponent(id)}`, { method: "DELETE" });
  if (!res.ok && res.status !== 404) throw new Error(await readError(res));
}

/** Roles a user may delegate to a token: never more than their own, never owner. */
export function grantableRoles(userRole: string): ApiTokenRole[] {
  const order: ApiTokenRole[] = ["viewer", "operator", "admin"];
  const rank: Record<string, number> = { viewer: 1, operator: 2, admin: 3, owner: 4 };
  return order.filter((r) => rank[r] <= (rank[userRole] ?? 1));
}

export const EXPIRY_OPTIONS: { value: number; label: string }[] = [
  { value: 30, label: "30 days" },
  { value: 90, label: "90 days" },
  { value: 365, label: "1 year" },
  { value: 0, label: "Never" },
];
