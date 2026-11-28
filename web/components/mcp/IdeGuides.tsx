"use client";

import { useMemo } from "react";
import { ConnectorTabs } from "@/components/connectors/ConnectorTabs";
import { buildGuides } from "@/lib/mcp-guides";
import { isInsecureRemote, TOKEN_PLACEHOLDER } from "@/lib/mcp-config";
import { GuideSteps } from "./GuideSteps";

type Props = {
  url: string;
  /** Freshly created plaintext token, or null to show a placeholder. */
  token: string | null;
};

export function IdeGuides({ url, token }: Props) {
  const tabs = useMemo(
    () => buildGuides({ url, token: token ?? TOKEN_PLACEHOLDER }).map((g) => ({
      id: g.id,
      label: g.label,
      content: <GuideSteps guide={g} />,
    })),
    [url, token],
  );

  return (
    <div className="panel mcp-guides">
      <div className="card-head"><div className="card-title">Connect your editor</div></div>
      {token ? (
        <p className="subtle">Snippets below include your new token. Copy them now; it won&apos;t be shown again.</p>
      ) : (
        <p className="subtle">
          Create a token above to fill it into these snippets, or replace <code>{TOKEN_PLACEHOLDER}</code> yourself.
        </p>
      )}
      {isInsecureRemote(url) && (
        <div className="form-error" style={{ marginBottom: 12 }}>
          This control plane is served over plain HTTP. Tokens will cross the network unencrypted; put it behind TLS
          before connecting from another machine.
        </div>
      )}
      <ConnectorTabs tabs={tabs} />
    </div>
  );
}
