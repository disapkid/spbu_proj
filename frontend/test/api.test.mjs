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
  await api.create({ title: "Title", summary: "Summary", documents: [file, file] });
  await api.edit(10, "New title", "New summary");
  await api.changeStatus(10, "approved");
  await api.uploadAvatar(file);
  assert.deepEqual(calls.map(c => [c.method ?? "GET", c.path]), [
    ["GET", "/api/v1/personal-data?userId=user+1"],
    ["GET", "/api/v1/applications?filter="],
    ["GET", "/api/v1/applications?filter=rejected"],
    ["PUT", "/api/v1/applications?userId=user+1"],
    ["PATCH", "/api/v1/applications/10?userId=user+1"],
    ["PATCH", "/api/v1/admin/applications/10/status"],
    ["PUT", "/api/v1/personal-data/avatar?userId=user+1"],
  ]);
  assert.ok(calls.every(c => c.headers.get("Authorization") === "Bearer test-token"));
  assert.equal(calls[1].headers.has("X-User-Role"), false);
  assert.equal(calls[2].headers.has("X-User-Role"), false);
  assert.deepEqual(calls[3].body.getAll("documents"), [file, file]);
  assert.equal(calls[6].body.get("avatar"), file);
  assert.deepEqual(JSON.parse(calls[5].body), { status: "approved" });
});

test("document download uses the session and returns the selected attachment bytes", async t => {
  const bytes = Uint8Array.of(0, 255, 128, 42);
  let response = new Response(bytes, { headers: { "Content-Type": "application/octet-stream" } });
  t.mock.method(globalThis, "fetch", async (path, options) => {
    assert.equal(path, "/api/v1/applications/12/documents/34");
    assert.equal(options.headers.get("Authorization"), "Bearer test-token");
    return response;
  });
  const api = createPortalApi({ userId: "alice", token: "test-token" }, assert.fail);
  const file = await api.downloadDocument(12, 34);
  assert.deepEqual(new Uint8Array(await file.arrayBuffer()), bytes);
  response = Response.json({ message: "Файл не найден" }, { status: 404 });
  await assert.rejects(api.downloadDocument(12, 34), /Файл не найден/);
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
