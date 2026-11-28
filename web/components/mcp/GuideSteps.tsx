import type { McpGuide } from "@/lib/mcp-guides";
import { CodeSnippet } from "./CodeSnippet";

export function GuideSteps({ guide }: { guide: McpGuide }) {
  return (
    <div className="mcp-guide">
      <p className="subtle mcp-guide-summary">{guide.summary}</p>
      <ol className="mcp-steps">
        {guide.steps.map((step, i) => (
          <li key={`${guide.id}-${i}`} className="mcp-step">
            <div className="mcp-step-title">{step.title}</div>
            <p className="subtle mcp-step-body">{step.body}</p>
            {step.link && (
              <a className="button sm" href={step.link.href}>{step.link.label}</a>
            )}
            {step.snippet && <CodeSnippet value={step.snippet} />}
          </li>
        ))}
      </ol>
    </div>
  );
}
