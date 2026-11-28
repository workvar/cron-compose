import assert from "node:assert/strict";
import { createApiToken, grantableRoles, listApiTokens, revokeApiToken } from "./api-tokens.ts";

// Role options never exceed the user's own role and never include owner
assert.deepEqual(grantableRoles("viewer"), ["viewer"]);
assert.deepEqual(grantableRoles("operator"), ["viewer", "operator"]);
assert.deepEqual(grantableRoles("admin"), ["viewer", "operator", "admin"]);
assert.deepEqual(grantableRoles("owner"), ["viewer", "operator", "admin"]);
assert.deepEqual(grantableRoles("unknown"), ["viewer"]);

// Fetch helpers: stub fetch and check requests and error handling
type Call = { url: string; init?: RequestInit };
const calls: Call[] = [];
let next: Response = new Response("{}");
globalThis.fetch = (async (url: string, init?: RequestInit) => {
  calls.push({ url, init });
  return next;
}) as typeof fetch;

next = new Response(JSON.stringify({ items: [{ id: "t1" }] }), { status: 200 });
assert.deepEqual(await listApiTokens(), [{ id: "t1" }]);
assert.equal(calls.at(-1)?.url, "/api/api-tokens");

next = new Response(JSON.stringify({ id: "t2", token: "ccpat_x" }), { status: 201 });
const created = await createApiToken({ name: "cursor", role: "viewer", expires_in_days: 30 });
assert.equal(created.token, "ccpat_x");
assert.equal(calls.at(-1)?.init?.method, "POST");
assert.deepEqual(JSON.parse(String(calls.at(-1)?.init?.body)), { name: "cursor", role: "viewer", expires_in_days: 30 });

next = new Response(JSON.stringify({ error: { code: "invalid", message: "name is required" } }), { status: 400 });
await assert.rejects(createApiToken({ name: "", role: "viewer", expires_in_days: 0 }), /name is required/);

next = new Response(null, { status: 204 });
await revokeApiToken("a/b");
assert.equal(calls.at(-1)?.url, "/api/api-tokens/a%2Fb");
assert.equal(calls.at(-1)?.init?.method, "DELETE");

// Revoking an already-gone token is not an error
next = new Response("", { status: 404 });
await revokeApiToken("gone");

next = new Response("boom", { status: 500 });
await assert.rejects(revokeApiToken("t1"), /boom/);

console.log("api-tokens: ok");
