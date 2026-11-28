"use client";

import { useEffect, useState } from "react";
import { revokeApiToken } from "@/lib/api-tokens";
import { mcpUrl } from "@/lib/mcp-config";
import type { ApiToken, CreatedApiToken } from "@/lib/types";
import { CodeSnippet } from "./CodeSnippet";
import { CreateTokenForm } from "./CreateTokenForm";
import { IdeGuides } from "./IdeGuides";
import { McpToolsPanel } from "./McpToolsPanel";
import { TokenList } from "./TokenList";
import { TokenReveal } from "./TokenReveal";

type Props = { userRole: string; initialTokens: ApiToken[] };

export function McpSetup({ userRole, initialTokens }: Props) {
  const [tokens, setTokens] = useState(initialTokens);
  const [created, setCreated] = useState<CreatedApiToken | null>(null);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [url, setUrl] = useState("");

  // The endpoint lives on whatever origin the UI was loaded from.
  useEffect(() => { setUrl(mcpUrl(window.location.origin)); }, []);

  function onCreated(t: CreatedApiToken) {
    setCreated(t);
    setTokens((prev) => [t, ...prev]);
  }

  async function revoke(t: ApiToken) {
    if (!window.confirm(`Revoke “${t.name}”? Editors using it will lose access immediately.`)) return;
    setBusyId(t.id);
    setError(null);
    try {
      await revokeApiToken(t.id);
      setTokens((prev) => prev.filter((x) => x.id !== t.id));
      if (created?.id === t.id) setCreated(null);
    } catch (err) {
      setError((err as Error).message || "Could not revoke token");
    } finally {
      setBusyId(null);
    }
  }

  return (
    <div className="mcp-page">
      <div className="panel">
        <div className="card-head"><div className="card-title">MCP endpoint</div></div>
        <p className="subtle">Streamable HTTP. Every request needs <code>Authorization: Bearer ccpat_…</code>.</p>
        {url && <CodeSnippet value={url} />}
      </div>

      <h2>API tokens</h2>
      <div className="panel">
        <div className="card-head"><div className="card-title">Create a token</div></div>
        <CreateTokenForm userRole={userRole} onCreated={onCreated} />
      </div>
      {created && <TokenReveal token={created} onDismiss={() => setCreated(null)} />}
      {error && <div className="form-error">{error}</div>}
      <TokenList items={tokens} busyId={busyId} onRevoke={revoke} />

      <h2>Setup guides</h2>
      {url && <IdeGuides url={url} token={created?.token ?? null} />}

      <McpToolsPanel />
    </div>
  );
}
