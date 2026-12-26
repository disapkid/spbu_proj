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
const draftPath = "/api/v1/application-draft";
const categories = await (await request("/api/v1/achievement-categories?q=10051", 200, { headers })).json();
assert.equal(categories[0].code, "10051");
const draftForm = new FormData();
draftForm.set("payload", JSON.stringify({
  revision: "", title: "Осенний семестр",
  achievements: [
    { categoryCode: "10051", description: "Занятие", links: ["123-45.6"], documentIds: [], fileCount: 0 },
    { categoryCode: "1005", description: "Публикация", links: [], documentIds: [], fileCount: 1 },
  ],
}));
draftForm.set("documents", new Blob([content], { type: "application/pdf" }), "proof.pdf");
const saved = await (await request(draftPath, 200, { method: "PUT", headers, body: draftForm })).json();
assert.equal(saved.status, "draft");
assert.deepEqual(await (await request(draftPath, 200, { headers })).json(), saved);
const history = async () => (await request("/api/v1/applications?filter=", 200, { headers })).json();
assert.deepEqual(await history(), []);
const submitted = await (await request(draftPath + "/submit", 200, {
  method: "POST",
  headers: { ...headers, ...json },
  body: JSON.stringify({ revision: saved.revision }),
})).json();
assert.equal(submitted.status, "submitted");
assert.deepEqual(await history(), [submitted]);
assert.equal(submitted.title, "Осенний семестр");
for (const field of ["summary", "documents"]) assert.ok(!(field in submitted));
assert.deepEqual(submitted.achievements, saved.achievements);
assert.deepEqual(submitted.achievements[0].links, ["123-45.6"]);
const edit = new FormData();
edit.set("payload", JSON.stringify({
  revision: submitted.revision, title: "Публикации за семестр",
  achievements: [
    { categoryCode: "10051", description: "Лекция", links: ["456"], documentIds: [], fileCount: 0 },
    { categoryCode: "1005", description: "Публикация", links: [], documentIds: [submitted.achievements[1].documents[0].id], fileCount: 0 },
  ],
}));
const updated = await (await request("/api/v1/applications/" + submitted.id, 200, { method: "PUT", headers, body: edit })).json();
assert.notEqual(updated.revision, submitted.revision);
assert.equal(updated.title, "Публикации за семестр");
assert.equal(updated.achievements[0].description, "Лекция");
assert.deepEqual(updated.achievements[0].links, ["456"]);
assert.deepEqual(updated.achievements[1], submitted.achievements[1]);
assert.deepEqual(await history(), [updated]);
await request(draftPath, 204, { headers });
const evidence = await request("/api/v1/achievement-documents/" + submitted.achievements[1].documents[0].id, 200, { headers });
assert.ok(content.equals(Buffer.from(await evidence.arrayBuffer())), "Achievement document differs");
