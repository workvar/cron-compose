"use client";

import { IconKey, IconTrash } from "@/components/icons";
import type { ApiToken } from "@/lib/types";

function expiryLabel(t: ApiToken): { text: string; expired: boolean } {
  if (!t.expires_at) return { text: "never expires", expired: false };
  const at = new Date(t.expires_at);
  const expired = at.getTime() < Date.now();
  return { text: `${expired ? "expired" : "expires"} ${at.toLocaleDateString()}`, expired };
}

function usedLabel(t: ApiToken): string {
  return t.last_used_at ? `last used ${new Date(t.last_used_at).toLocaleString()}` : "never used";
}

type Props = { items: ApiToken[]; busyId: string | null; onRevoke: (t: ApiToken) => void };

export function TokenList({ items, busyId, onRevoke }: Props) {
  if (items.length === 0) {
    return <div className="panel"><div className="empty">No tokens yet.</div></div>;
  }
  return (
    <div className="stack">
      {items.map((t) => {
        const exp = expiryLabel(t);
        return (
          <div key={t.id} className="panel">
            <div className="row">
              <div className="cluster" style={{ flexWrap: "nowrap" }}>
                <span className="mini-icon"><IconKey /></span>
                <div>
                  <div style={{ fontWeight: 700, color: "var(--text)" }}>
                    {t.name} <span className={`status ${exp.expired ? "danger" : "neutral"}`}>{t.role}</span>
                  </div>
                  <div className="subtle" style={{ fontSize: 12 }}>
                    <span className="mono">{t.prefix}…</span> · {usedLabel(t)} · {exp.text}
                  </div>
                </div>
              </div>
              <button
                type="button"
                className="button danger sm"
                disabled={busyId === t.id}
                onClick={() => onRevoke(t)}
              >
                <IconTrash /> Revoke
              </button>
            </div>
          </div>
        );
      })}
    </div>
  );
}
