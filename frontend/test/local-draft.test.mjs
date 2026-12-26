import assert from "node:assert/strict";
import test from "node:test";
import { createLocalDraftRepository } from "../.build/infrastructure/local-draft.js";

function makeStorage() {
  const items = new Map();
  return {
    getItem: key => items.get(key) ?? null,
    setItem: (key, value) => items.set(key, value),
    removeItem: key => items.delete(key),
  };
}

const draft = {
  status: "draft",
  achievements: [
    { categoryCode: "7006.1", description: "  Первая строка\nВторая строка  " },
    { categoryCode: "7006.1", description: "" },
  ],
};

test("reopening a draft restores repeated categories, order and unfinished descriptions", () => {
  const storage = makeStorage();
  const repository = createLocalDraftRepository("alice", storage);
  assert.equal(repository.load(), null);
  repository.save({
    ...draft,
    userId: "alice",
    achievements: draft.achievements.map(item => ({ ...item, hint: "Подсказка" })),
  });
  assert.deepEqual(JSON.parse(storage.getItem("spbu.draft.alice")), draft);
  assert.deepEqual(createLocalDraftRepository("alice", storage).load(), draft);
});

test("replacing or removing a draft only affects its owner", () => {
  const storage = makeStorage();
  const alice = createLocalDraftRepository("alice", storage);
  const bob = createLocalDraftRepository("bob", storage);
  const updated = { status: "draft", achievements: [{ categoryCode: "1005", description: "" }] };
  alice.save(draft);
  assert.equal(bob.load(), null);
  bob.save(draft);
  alice.save(updated);
  assert.deepEqual(alice.load(), updated);
  assert.deepEqual(bob.load(), draft);
  alice.remove();
  assert.equal(alice.load(), null);
  assert.deepEqual(bob.load(), draft);
});

test("invalid stored drafts report a readable error and keep the original data", () => {
  const storage = makeStorage();
  const repository = createLocalDraftRepository("alice", storage);
  const key = "spbu.draft.alice";
  storage.setItem(key, "{");
  assert.throws(() => repository.load(), /черновик повреждён/);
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
    assert.throws(() => repository.load(), /Неверный формат сохранённого черновика/);
    assert.equal(storage.getItem(key), raw);
  }
});

test("storage failures identify the failed operation and preserve the last saved draft", () => {
  const storage = makeStorage();
  const repository = createLocalDraftRepository("alice", storage);
  repository.save(draft);
  const fail = () => { throw new Error("Storage unavailable"); };
  storage.setItem = fail;
  assert.throws(() => repository.save({ ...draft, achievements: draft.achievements.slice(1) }),
    /Не удалось сохранить черновик/);
  assert.deepEqual(repository.load(), draft);
  storage.removeItem = fail;
  assert.throws(() => repository.remove(), /Не удалось удалить черновик/);
  assert.deepEqual(repository.load(), draft);
  storage.getItem = fail;
  assert.throws(() => repository.load(), /Не удалось прочитать черновик/);
});
