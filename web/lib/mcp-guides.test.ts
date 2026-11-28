import assert from "node:assert/strict";
import { register } from "node:module";

// mcp-guides imports "./mcp-config" without an extension (as Next expects), which
// node's type-stripping loader can't resolve. Add ".ts" to relative imports here.
register(
  "data:text/javascript," + encodeURIComponent(`
    export async function resolve(spec, ctx, next) {
      if (/^\\.\\.?\\//.test(spec) && !/\\.[a-z]+$/i.test(spec)) return next(spec + ".ts", ctx);
      return next(spec, ctx);
    }`),
  import.meta.url,
);

const { buildGuides } = await import("./mcp-guides.ts");

const t = { url: "https://cc.example.com/api/v1/mcp", token: "ccpat_abc" };
const guides = buildGuides(t);

assert.deepEqual(
  guides.map((g) => g.id),
  ["cursor", "claude-code", "codex", "claude-desktop", "vscode", "windsurf", "other"],
);

for (const g of guides) {
  assert.ok(g.label && g.summary, `${g.id} needs a label and summary`);
  assert.ok(g.steps.length >= 2, `${g.id} needs at least two steps`);
  for (const s of g.steps) assert.ok(s.title && s.body, `${g.id} step missing text`);
}

// Every guide shows the endpoint somewhere
for (const g of guides) {
  const text = JSON.stringify(g);
  assert.ok(text.includes(t.url) || text.includes(encodeURIComponent(t.url)) || g.id === "cursor", `${g.id} lacks url`);
}

// Cursor's first step is the one-click link
const cursor = guides.find((g) => g.id === "cursor")!;
assert.match(cursor.steps[0].link?.href ?? "", /^cursor:\/\/anysphere\.cursor-deeplink\/mcp\/install\?/);

// Guides that should never embed the token
for (const id of ["vscode"]) {
  const g = guides.find((x) => x.id === id)!;
  assert.ok(!JSON.stringify(g).includes("ccpat_abc"), `${id} must not embed the token`);
}

// Codex only puts the token in the env export steps
const codex = guides.find((g) => g.id === "codex")!;
const withToken = codex.steps.filter((s) => s.snippet?.includes("ccpat_abc")).map((s) => s.title);
assert.deepEqual(withToken, ["Store the token", "On Windows (PowerShell)"]);

console.log("mcp-guides: ok");
