import type { CreatedApiToken } from "@/lib/types";
import { CodeSnippet } from "./CodeSnippet";

/** Shows a just-created token once, with a warning that it can't be retrieved again. */
export function TokenReveal({ token, onDismiss }: { token: CreatedApiToken; onDismiss: () => void }) {
  return (
    <div className="panel mcp-reveal">
      <div className="row">
        <div className="card-title">Token “{token.name}” created</div>
        <button type="button" className="button ghost sm" onClick={onDismiss}>Done</button>
      </div>
      <p className="subtle">Copy it now. CronCompose only stores a hash, so it can&apos;t be shown again.</p>
      <CodeSnippet value={token.token} />
    </div>
  );
}
