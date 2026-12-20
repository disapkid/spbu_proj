import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";

const origin = `http://127.0.0.1:${process.env.APP_HTTP_PORT || 8080}`;

async function request(path, status, options = {}) {
  const response = await fetch(origin + path, {
    ...options,
    redirect: "error",
    signal: AbortSignal.timeout(15000),
  });
  assert.equal(response.status, status, `${options.method ?? "GET"} ${path.split("?")[0]} returned ${response.status}`);
  return response;
}

const html = await (await request("/", 200)).text();
const assets = [...html.matchAll(/(?:src|href)="\.(\/assets\/[^"]+)"/g)].map(match => match[1]);
for (const file of ["main.js", "styles.css"]) {
  const path = assets.find(asset => asset.endsWith(`/${file}`));
  assert.ok(path, `Missing ${file} in index.html`);
  const asset = await request(path, 200);
  assert.ok((await asset.text()).length > 0, `Empty ${file}`);
}

await request("/api/v1/applications?filter=", 401);
const credentials = { login: `ci-${randomUUID()}`, password: `Ci1!${randomUUID()}` };
const json = { "Content-Type": "application/json" };
const registered = await request("/api/v1/auth/register", 201, {
  method: "POST",
  headers: json,
  body: JSON.stringify({ ...credentials, name: "Тест", surname: "Иванов", email: "ci@example.org" }),
});
const { userId } = await registered.json();
const login = await request("/api/v1/auth/login", 200, {
  method: "POST",
  headers: json,
  body: JSON.stringify(credentials),
});
const session = await login.json();
assert.equal(session.userId, userId);
const headers = { Authorization: `Bearer ${session.token}` };

const content = Buffer.from(`%PDF-1.7\n${randomUUID()}\n%%EOF\n`);
const form = new FormData();
form.set("title", "Проверка CI");
form.set("summary", "Заявка с вложением");
form.set("documents", new Blob([content], { type: "application/pdf" }), "test.pdf");
const created = await request(`/api/v1/applications?userId=${userId}`, 200, { method: "PUT", headers, body: form });
const application = await created.json();
assert.equal(application.status, "submitted");
assert.equal(application.documents.length, 1);

const path = `/api/v1/applications/${application.id}/documents/${application.documents[0].id}`;
const downloaded = await request(path, 200, { headers });
assert.ok(content.equals(Buffer.from(await downloaded.arrayBuffer())), "Attachment content differs");
