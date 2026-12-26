import assert from "node:assert/strict";
import test from "node:test";
import { legacyDraft } from "../.build/infrastructure/local-draft.js";

function makeStorage() {
  const items = new Map();
  return {
    getItem: key => items.get(key) ?? null,
    setItem: (key, value) => items.set(key, value),
    removeItem: key => items.delete(key),
  };
}

const categories = [{ code: "7006.1" }, { code: "1005" }];
const draft = {
  status: "draft",
  achievements: [
    { categoryCode: "7006.1", description: "  Первая строка\nВторая строка  " },
    { categoryCode: "7006.1", description: "" },
  ],
};

test("reopening a draft restores repeated categories, order and unfinished descriptions", () => {
  const storage = makeStorage();
  const repository = legacyDraft("alice", storage);
  assert.equal(repository.load(categories), null);
  storage.setItem("spbu.draft.alice", JSON.stringify({
    ...draft,
    userId: "alice",
    achievements: draft.achievements.map(item => ({ ...item, hint: "Подсказка" })),
  }));
  assert.deepEqual(legacyDraft("alice", storage).load(categories),
    draft.achievements.map(item => ({ ...item, links: [], documents: [] })));
});

test("removing a migrated browser draft only affects its owner", () => {
  const storage = makeStorage();
  const alice = legacyDraft("alice", storage);
  const bob = legacyDraft("bob", storage);
  storage.setItem("spbu.draft.alice", JSON.stringify(draft));
  assert.equal(bob.load(categories), null);
  storage.setItem("spbu.draft.bob", JSON.stringify(draft));
  alice.load(categories);
  alice.remove();
  assert.equal(alice.load(categories), null);
  assert.equal(bob.load(categories).length, 2);
});

test("invalid stored drafts report a readable error and keep the original data", () => {
  const storage = makeStorage();
  const repository = legacyDraft("alice", storage);
  const key = "spbu.draft.alice";
  storage.setItem(key, "{");
  assert.throws(() => repository.load(categories), /черновик повреждён/);
  assert.equal(storage.getItem(key), "{");
  for (const value of [
    null,
    { ...draft, status: "submitted" },
    { status: "draft" },
    { status: "draft", achievements: {} },
    { status: "draft", achievements: [] },
    { status: "draft", achievements: [draft.achievements[0], null] },
    { status: "draft", achievements: [{ categoryCode: "unknown", description: "" }] },
    { status: "draft", achievements: [{ categoryCode: 1005, description: "" }] },
    { status: "draft", achievements: [{ categoryCode: "1005", description: null }] },
  ]) {
    const raw = JSON.stringify(value);
    storage.setItem(key, raw);
    assert.throws(() => repository.load(categories), /Неверный формат сохранённого черновика/);
    assert.equal(storage.getItem(key), raw);
  }
});

test("storage failures identify the failed operation and preserve the last saved draft", () => {
  const storage = makeStorage();
  const repository = legacyDraft("alice", storage);
  storage.setItem("spbu.draft.alice", JSON.stringify(draft));
  const fail = () => { throw new Error("Storage unavailable"); };
  repository.load(categories);
  storage.removeItem = fail;
  assert.throws(() => repository.remove(), /Не удалось удалить черновик/);
  assert.equal(repository.load(categories).length, 2);
  storage.getItem = fail;
  assert.throws(() => repository.load(categories), /Не удалось прочитать черновик/);
});

test("migration never deletes a browser draft changed since it was read", () => {
  const storage = makeStorage();
  const repository = legacyDraft("alice", storage);
  storage.setItem("spbu.draft.alice", JSON.stringify(draft));
  repository.load(categories);
  storage.setItem("spbu.draft.alice", "newer copy");
  repository.remove();
  assert.equal(storage.getItem("spbu.draft.alice"), "newer copy");
});
