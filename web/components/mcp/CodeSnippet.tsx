import CopyButton from "@/components/CopyButton";

/** A dark code block with a copy button, matching the install-command blocks. */
export function CodeSnippet({ value }: { value: string }) {
  return (
    <div className="code-block mcp-snippet">
      <pre className="review-script">{value}</pre>
      <CopyButton value={value} />
    </div>
  );
}
