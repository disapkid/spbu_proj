import assert from "node:assert/strict";
import test from "node:test";
import { authApi, createPortalApi, readSession, saveSession } from "../.build/infrastructure/api.js";

test("portal requests use the session, filters and multipart fields from OpenAPI", async t => {
  const calls = [];
  t.mock.method(globalThis, "fetch", async (path, options) => {
    calls.push({ path, ...options });
    return new Response(null, { status: 204 });
  });
  const api = createPortalApi({ userId: "user 1", token: "test-token" }, assert.fail);
  await api.profile();
  await api.list("");
  await api.list("rejected");
  const file = new File(["test"], "test.png");
  await api.changeStatus(10, "approved", "v1");
  await api.uploadAvatar(file);
  assert.deepEqual(calls.map(c => [c.method ?? "GET", c.path]), [
    ["GET", "/api/v1/personal-data?userId=user+1"],
    ["GET", "/api/v1/applications?filter="],
    ["GET", "/api/v1/applications?filter=rejected"],
    ["PATCH", "/api/v1/admin/applications/10/status"],
    ["PUT", "/api/v1/personal-data/avatar?userId=user+1"],
  ]);
  assert.ok(calls.every(c => c.headers.get("Authorization") === "Bearer test-token"));
  assert.equal(calls[1].headers.has("X-User-Role"), false);
  assert.equal(calls[2].headers.has("X-User-Role"), false);
  assert.equal(calls[4].body.get("avatar"), file);
  assert.deepEqual(JSON.parse(calls[3].body), { status: "approved", revision: "v1" });
});

test("document download uses the session and returns the selected attachment bytes", async t => {
  const bytes = Uint8Array.of(0, 255, 128, 42);
  let response = new Response(bytes, { headers: { "Content-Type": "application/octet-stream" } });
  t.mock.method(globalThis, "fetch", async (path, options) => {
    assert.equal(path, "/api/v1/achievement-documents/34");
    assert.equal(options.headers.get("Authorization"), "Bearer test-token");
    return response;
  });
  const api = createPortalApi({ userId: "alice", token: "test-token" }, assert.fail);
  const file = await api.downloadAchievementDocument(34);
  assert.deepEqual(new Uint8Array(await file.arrayBuffer()), bytes);
  response = Response.json({ message: "Файл не найден" }, { status: 404 });
  await assert.rejects(api.downloadAchievementDocument(34), /Файл не найден/);
});

test("restored session loads the saved avatar or leaves initials when empty", async t => {
  const session = { userId: "user 1", token: "test-token" };
  const bytes = Uint8Array.of(137, 80, 78, 71);
  let response = new Response(bytes, { headers: { "Content-Type": "image/png" } });
  t.mock.method(globalThis, "fetch", async (path, options) => {
    assert.equal(path, "/api/v1/personal-data/avatar?userId=user+1");
    assert.equal(options.headers.get("Authorization"), "Bearer test-token");
    return response;
  });
  const image = await createPortalApi(session, assert.fail).readAvatar();
  assert.equal(image.type, "image/png");
  assert.deepEqual(new Uint8Array(await image.arrayBuffer()), bytes);
  response = new Response(null, { status: 204 });
  assert.equal(await createPortalApi(session, assert.fail).readAvatar(), null);
});

test("protected 401 expires the session; login and registration report the server error", async t => {
  let expired = 0;
  t.mock.method(globalThis, "fetch", async () => Response.json({message: "Ошибка входа"}, {status: 401}));
  const api = createPortalApi({ userId: "u", token: "token" }, () => expired++);
  await assert.rejects(api.profile(), /Ошибка входа/);
  await assert.rejects(authApi.login("test", "bad"), /Ошибка входа \(HTTP 401\)/);
  assert.equal(expired, 1);
});

test("tabs share a valid session and logout overrides legacy tab sessions", t => {
  function makeStorage() {
    const items = new Map();
    return {
      getItem: key => items.get(key) ?? null,
      setItem: (key, value) => items.set(key, value),
      removeItem: key => items.delete(key),
    };
  }
  const key = "spbu.session";
  const shared = makeStorage();
  let tab = makeStorage();
  const session = { token: "test", userId: "u", expiresAt: new Date(Date.now() + 100000).toISOString() };
  for (const [name, get] of [["localStorage", () => shared], ["sessionStorage", () => tab]]) {
    const previous = Object.getOwnPropertyDescriptor(globalThis, name);
    Object.defineProperty(globalThis, name, { configurable: true, get });
    t.after(() => {
      if (previous) Object.defineProperty(globalThis, name, previous);
      else Reflect.deleteProperty(globalThis, name);
    });
  }

  tab.setItem(key, JSON.stringify(session));
  assert.deepEqual(readSession(), session);
  assert.equal(tab.getItem(key), null);
  tab = makeStorage();
  assert.deepEqual(readSession(), session);
  saveSession(null);
  tab.setItem(key, JSON.stringify(session));
  assert.equal(readSession(), null);
  assert.equal(tab.getItem(key), null);

  saveSession(session);
  tab = makeStorage();
  assert.deepEqual(readSession(), session);
  saveSession({ ...session, expiresAt: "2000-01-01T00:00:00Z" });
  assert.equal(readSession(), null);
});

test("sign-in sends only login and password to the public endpoint", async t => {
  const session = { userId: "u", token: "issued-token", expiresAt: "2099-01-01T00:00:00Z" };
  t.mock.method(globalThis, "fetch", async (path, options) => {
    assert.equal(path, "/api/v1/auth/login");
    assert.equal(options.method, "POST");
    assert.equal(new Headers(options.headers).has("Authorization"), false);
    assert.deepEqual(JSON.parse(options.body), { login: "teacher", password: "example password" });
    return Response.json(session);
  });
  assert.deepEqual(await authApi.login("teacher", "example password"), session);
});

test("draft API groups new files by achievement, retains saved IDs and sends the current revision", async t => {
  const calls = [];
  const draft = { status: "draft", title: "Лекции", revision: "new version", achievements: [] };
  let response = new Response(null, { status: 204 });
  t.mock.method(globalThis, "fetch", async (path, options) => {
    calls.push({ path, ...options });
    return response;
  });
  const api = createPortalApi({ userId: "u", token: "test-token" }, assert.fail);
  assert.equal(await api.loadDraft(), null);
  const file = name => new File(["abc"], name);
  const first = file("1.pdf"), second = file("2.docx"), third = file("3.png");
  response = Response.json(draft);
  assert.deepEqual(await api.saveDraft("", "Лекции", [
    { categoryCode: "1005", description: "", links: [" https://a.ru ", "", "1-."], documents: [], files: [first, second] },
    { categoryCode: "1025", description: "Text", links: [], documents: [{ id: 7 }], files: [third] },
  ]), draft);
  const { headers, body } = calls.at(-1);
  assert.equal(headers.has("Content-Type"), false);
  assert.deepEqual(JSON.parse(body.get("payload")), {
    revision: "", title: "Лекции",
    achievements: [
      { categoryCode: "1005", description: "", links: ["https://a.ru", "1-."], documentIds: [], fileCount: 2 },
      { categoryCode: "1025", description: "Text", links: [], documentIds: [7], fileCount: 1 },
    ],
  });
  assert.deepEqual(body.getAll("documents"), [first, second, third]);
  response = Response.json(draft);
  assert.deepEqual(await api.loadDraft(), draft);
  response = new Response("bytes");
  assert.equal(await (await api.downloadAchievementDocument(7)).text(), "bytes");
  response = Response.json({ id: 1 });
  assert.deepEqual(await api.submitDraft("new version"), { id: 1 });
  assert.deepEqual(JSON.parse(calls.at(-1).body), { revision: "new version" });
  response = new Response(null, { status: 204 });
  await api.deleteDraft("v +1");
  assert.deepEqual(calls.map(c => [c.method ?? "GET", c.path]), [
    ["GET", "/api/v1/application-draft"],
    ["PUT", "/api/v1/application-draft"],
    ["GET", "/api/v1/application-draft"],
    ["GET", "/api/v1/achievement-documents/7"],
    ["POST", "/api/v1/application-draft/submit"],
    ["DELETE", "/api/v1/application-draft?revision=v+%2B1"],
  ]);
  assert.ok(calls.every(call => call.headers.get("Authorization") === "Bearer test-token"));
});

test("a stale draft returns an actionable error without expiring the session", async t => {
  t.mock.method(globalThis, "fetch", async () => Response.json({ message: "Conflict" }, { status: 409 }));
  const api = createPortalApi({ userId: "u", token: "test-token" }, assert.fail);
  await assert.rejects(api.saveDraft("old", "", []), /Скопируйте свои правки/);
  await assert.rejects(api.submitDraft("old"), /Скопируйте свои правки/);
  await assert.rejects(api.deleteDraft("old"), /Скопируйте свои правки/);
});

test("editing an application sends the title, current revision, retained IDs and new files", async t => {
  const file = new File(["test"], "new.pdf");
  t.mock.method(globalThis, "fetch", async (url, options) => {
    assert.equal(url, "/api/v1/applications/14");
    assert.equal(options.method, "PUT");
    assert.equal(options.headers.get("Authorization"), "Bearer test-token");
    assert.deepEqual(JSON.parse(options.body.get("payload")), {
      revision: "v1", title: "Весна",
      achievements: [{ categoryCode: "1005", description: "Описание", links: ["123"], documentIds: [8], fileCount: 1 }],
    });
    assert.deepEqual(options.body.getAll("documents"), [file]);
    return Response.json({ id: 14, revision: "v2" });
  });
  const api = createPortalApi({ userId: "alice", token: "test-token" }, assert.fail);
  const updated = await api.updateApplication(14, "v1", "Весна", [
    { categoryCode: "1005", description: "Описание", links: [" 123 ", ""], documents: [{ id: 8 }], files: [file] },
  ]);
  assert.equal(updated.revision, "v2");
});
