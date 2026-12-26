import assert from "node:assert/strict";
import test from "node:test";
import { AchievementError, createApplicationEditor, createDraftEditor, DraftConflictError, InvalidDraftError } from "../.build/application/drafts.js";
import { isEvidenceLink, maxDocumentBytes, maxTotalBytes } from "../.build/domain/evidence.js";

const lesson = { code: "10051", name: "Занятие", descriptionHint: "Укажите тему" };
const seminar = { code: "10053", name: "Семинар", descriptionHint: "Укажите дату" };
const file = (name = "doc.pdf", size = 1) => ({ name, size });

function makeRepository() {
  let saved = null, version = 0, nextId = 0;
  const uploads = [];
  function check(revision) {
    if (revision !== (saved?.revision ?? "")) throw new DraftConflictError();
  }
  return {
    uploads,
    searchCategories: async () => [lesson, seminar],
    loadDraft: async () => saved,
    async saveDraft(revision, title, items) {
      check(revision);
      const achievements = items.map(({ categoryCode, description, links, documents, files }) => {
        uploads.push(...files);
        return {
          categoryCode, description, links: links.map(link => link.trim()).filter(Boolean),
          documents: [...documents, ...files.map(file => ({ ...file, id: ++nextId }))],
        };
      });
      saved = { status: "draft", title, revision: String(++version), achievements };
      return saved;
    },
    async deleteDraft(revision) {
      check(revision);
      saved = null;
    },
    async submitDraft(revision) {
      check(revision);
      const application = { status: "submitted", title: saved.title, achievements: saved.achievements };
      saved = null;
      return application;
    },
  };
}

async function open(repository, legacy = { load: () => null, remove() {} }) {
  const editor = createDraftEditor(repository, legacy);
  await editor.restore();
  return editor;
}

test("a draft can contain repeated categories, unfinished descriptions and no evidence", async () => {
  const repository = makeRepository();
  const editor = await open(repository);
  assert.equal(editor.hasSavedDraft, false);
  await assert.rejects(editor.save(), /Добавьте хотя бы одно достижение/);
  assert.equal(await repository.loadDraft(), null);
  editor.selectCategory(lesson);
  editor.describe(0, "Открытое занятие");
  editor.selectCategory(lesson);
  editor.selectCategory(seminar);
  editor.describe(2, "Научный семинар");
  await editor.save();
  assert.equal(editor.hasSavedDraft, true);
  const reopened = await open(repository);
  assert.equal(reopened.category("10051"), lesson);
  assert.deepEqual(reopened.achievements.map(({ categoryCode, description }) => [categoryCode, description]), [
    ["10051", "Открытое занятие"], ["10051", ""], ["10053", "Научный семинар"],
  ]);
});

test("a changed category keeps text and evidence, while the saved copy is isolated", async () => {
  const repository = makeRepository();
  const editor = await open(repository);
  editor.selectCategory(lesson);
  editor.describe(0, "Текст");
  editor.setLinks(0, [" https://example.org ", "   ", "1-."]);
  editor.setFiles(0, [file()]);
  editor.selectCategory(seminar);
  editor.describe(1, "Второе");
  await editor.save();
  const reopened = await open(repository);
  reopened.selectCategory(seminar, 0);
  assert.equal(reopened.achievements[0].description, "Текст");
  assert.deepEqual(reopened.achievements[0].links, ["https://example.org", "1-."]);
  reopened.removeDocument(0, 0);
  reopened.describe(0, "Уточнение");
  assert.equal(reopened.achievements[1].description, "Второе");
  reopened.removeAchievement(1);
  assert.equal((await repository.loadDraft()).achievements[0].documents.length, 1);
  await reopened.save();
  assert.deepEqual((await repository.loadDraft()).achievements, [{
    categoryCode: seminar.code, description: "Уточнение", links: ["https://example.org", "1-."], documents: [],
  }]);
  await reopened.discard();
  assert.equal(reopened.hasSavedDraft, false);
  assert.deepEqual(reopened.achievements, []);
  assert.equal(await repository.loadDraft(), null);
});

test("the unsaved indicator clears when the editor returns to the saved content", async () => {
  const editor = await open(makeRepository());
  assert.equal(editor.hasUnsavedChanges, false);
  editor.selectCategory(lesson);
  assert.equal(editor.hasUnsavedChanges, true);
  editor.describe(0, "Текст");
  await editor.save();
  assert.equal(editor.hasUnsavedChanges, false);
  editor.selectCategory(seminar, 0);
  assert.equal(editor.hasUnsavedChanges, true);
  editor.selectCategory(lesson, 0);
  editor.describe(0, "Новый текст");
  assert.equal(editor.hasUnsavedChanges, true);
  editor.describe(0, "Текст");
  assert.equal(editor.hasUnsavedChanges, false);
  editor.selectCategory(lesson);
  editor.removeAchievement(1);
  assert.equal(editor.hasUnsavedChanges, false);
  editor.setLinks(0, ["123"]);
  assert.equal(editor.hasUnsavedChanges, true);
  editor.setLinks(0, ["  "]);
  assert.equal(editor.hasUnsavedChanges, false);
  editor.setFiles(0, [file()]);
  assert.equal(editor.hasUnsavedChanges, true);
  editor.setFiles(0, []);
  assert.equal(editor.hasUnsavedChanges, false);
});

test("a stale tab cannot overwrite, delete or submit another version and no longer reports saved", async () => {
  const repository = makeRepository();
  const first = await open(repository);
  first.selectCategory(lesson);
  first.describe(0, "Описание");
  first.setLinks(0, ["123"]);
  await first.save();
  const second = await open(repository);
  first.describe(0, "Правка");
  await first.save();
  await assert.rejects(second.save(), DraftConflictError);
  assert.equal(second.hasUnsavedChanges, true);
  await assert.rejects(second.discard(), DraftConflictError);
  await assert.rejects(second.submit(), DraftConflictError);
  assert.equal(second.achievements[0].description, "Описание");
  assert.equal((await repository.loadDraft()).achievements[0].description, "Правка");
  const third = await open(repository);
  await first.discard();
  await assert.rejects(third.save(), DraftConflictError);
  assert.equal(third.hasUnsavedChanges, true);
  assert.equal(await repository.loadDraft(), null);
});

test("draft upload and submission failures preserve edits, then retry uses the accepted documents", async () => {
  const repository = makeRepository();
  const { saveDraft, submitDraft } = repository;
  repository.saveDraft = async () => { throw new Error("Ошибка записи"); };
  const editor = await open(repository);
  editor.selectCategory(lesson);
  editor.setTitle("Осень");
  editor.describe(0, "Текст");
  const files = [file(), file("demo.DOCX")];
  editor.setFiles(0, files);
  await assert.rejects(editor.submit(), /Ошибка записи/);
  assert.equal(editor.hasSavedDraft, false);
  assert.deepEqual(editor.achievements[0].files, files);
  repository.saveDraft = saveDraft;
  repository.submitDraft = async () => { throw new Error("Не удалось подать"); };
  await assert.rejects(editor.submit(), /Не удалось подать/);
  assert.equal(editor.hasSavedDraft, true);
  assert.deepEqual(editor.achievements[0].files, []);
  assert.equal(editor.achievements[0].documents.length, 2);
  repository.submitDraft = submitDraft;
  assert.equal((await editor.submit()).status, "submitted");
  assert.deepEqual(repository.uploads, files);
  assert.deepEqual(editor.achievements, []);
  assert.equal(editor.hasSavedDraft, false);
  assert.equal(await repository.loadDraft(), null);
});

test("only a successful migration or explicit discard retires the old browser draft", async () => {
  const repository = makeRepository();
  const legacy = {
    load: () => [{ categoryCode: lesson.code, description: "Текст", links: [], documents: [] }],
    remove() { this.load = () => null; },
  };
  const editor = await open(repository, legacy);
  assert.equal(editor.imported, true);
  assert.equal(editor.hasUnsavedChanges, true);
  const { saveDraft } = repository;
  repository.saveDraft = async () => { throw new Error("Нет сети"); };
  await assert.rejects(editor.save(), /Нет сети/);
  assert.ok(legacy.load());
  repository.saveDraft = saveDraft;
  await editor.save();
  assert.equal(legacy.load(), null);
  assert.equal(editor.imported, false);
  let read = false;
  legacy.load = () => { read = true; throw new InvalidDraftError(); };
  const reopened = await open(repository, legacy);
  assert.equal(reopened.achievements[0].description, "Текст");
  await reopened.discard();
  assert.equal(read, false);
  assert.throws(() => legacy.load(), InvalidDraftError);
});

test("a damaged browser draft can be discarded explicitly", async () => {
  const repository = makeRepository();
  const legacy = {
    load() { throw new InvalidDraftError(); },
    remove() { this.load = () => null; },
  };
  const editor = createDraftEditor(repository, legacy);
  await assert.rejects(editor.restore(), InvalidDraftError);
  await editor.discard();
  assert.deepEqual(editor.achievements, []);
  editor.selectCategory(seminar);
  await editor.save();
  assert.equal((await repository.loadDraft()).achievements[0].categoryCode, seminar.code);
});

test("each achievement needs its own evidence, blank links do not count, invalid links fail even with a file", async () => {
  const repository = makeRepository();
  const editor = await open(repository);
  editor.selectCategory(lesson);
  editor.setTitle("Семинары");
  editor.describe(0, "Текст");
  editor.setLinks(0, ["http://example.org", "12.4-1"]);
  editor.selectCategory(seminar);
  editor.describe(1, "   ");
  await assert.rejects(editor.submit(), /№ 2.*описание/);
  editor.describe(1, "Описание");
  editor.setLinks(1, [" ", ""]);
  await assert.rejects(editor.submit(), /№ 2.*документ/);
  editor.setFiles(1, [file()]);
  editor.setLinks(1, ["123", "bad"]);
  await assert.rejects(editor.save(), /№ 2.*поле № 2/);
  await assert.rejects(editor.submit(), /№ 2.*поле № 2/);
  assert.deepEqual(repository.uploads, []);
  editor.setLinks(1, [""]);
  const submitted = await editor.submit();
  assert.deepEqual(submitted.achievements[0].links, ["http://example.org", "12.4-1"]);
  assert.equal(submitted.achievements[1].documents.length, 1);
});

test("evidence accepts absolute HTTP(S) URLs and registration codes of at least three characters containing a digit", () => {
  for (const value of ["1.-", "123", "0-0", "12.34-5", "https://example.org/%20", "https://example.org/#a%01b", "HTTP://пример.рф:8080/путь?a=1",
    "http://[::1]:8080/path", "http://127.0.0.1:8080/query"]) {
    assert.equal(isEvidenceLink(value), true, value);
  }
  for (const value of ["", "..-", "12", "1-", "1.a", "12 34", "ftp://x", "example.org", "https:///x",
    "https://", "https://a b", "https://a:65536", "https://host/%xy", "https://example.org/#a\x01b", "https://example.org/#a\x7fb", "https://host/?q=%xy",
    "https://example.org]/", "https://ex<ample.org/", "https://ex>ample.org/", "https://256.0.0.1/", "https://127.1/", "https://0x7f000001/", "https://%65xample.org/",
    "https://%FF.example/", "https://%C2%A0.example/", "https://\u200b/", "https://\uff1c.example/",
    "https://host:123:456/", "javascript:alert(1)", "https://a\\b"]) {
    assert.equal(isEvidenceLink(value), false, value);
  }
});

test("file validation checks extension, per-file limits and the whole draft including saved documents", async () => {
  const editor = await open(makeRepository());
  editor.selectCategory(lesson);
  for (const bad of [file("a.JPEG", 0), file("a.png", maxDocumentBytes + 1), file("a.pdf.exe")]) {
    editor.setFiles(0, [bad]);
    await assert.rejects(editor.save(), /форматы|10 МиБ/);
  }
  editor.setFiles(0, [file("a.JPEG", maxDocumentBytes), file("b.doc", maxDocumentBytes - 1), file("c.jpg")]);
  await editor.save();
  editor.selectCategory(seminar);
  const remaining = maxTotalBytes - 2 * maxDocumentBytes;
  editor.setFiles(1, [file("d.docx", remaining + 1)]);
  await assert.rejects(editor.save(), /25 МиБ/);
  editor.setFiles(1, [file("d.docx", remaining - 1)]);
  await editor.save();
  editor.setFiles(1, [file("e.png", 1)]);
  await editor.save();
  editor.setFiles(0, [file("f.pdf", 1)]);
  await assert.rejects(editor.save(), /25 МиБ/);
});

test("failed server reads do not fall back to an obsolete local copy, retry uses the server", async () => {
  const repository = makeRepository();
  const original = await open(repository);
  original.selectCategory(lesson);
  await original.save();
  const { loadDraft } = repository;
  repository.loadDraft = async () => { throw new Error("Сеть недоступна"); };
  let reads = 0;
  const editor = createDraftEditor(repository, { load() { reads++; }, remove: assert.fail });
  await assert.rejects(editor.restore(), /Сеть недоступна/);
  assert.equal(reads, 0);
  repository.loadDraft = loadDraft;
  await editor.restore();
  assert.equal(editor.hasSavedDraft, true);
  assert.equal(editor.achievements[0].categoryCode, lesson.code);
  await editor.discard();
  assert.equal(reads, 0);
});

test("browser storage errors cannot roll back a saved or submitted server draft", async () => {
  const repository = makeRepository();
  const fail = () => { throw new Error("storage denied"); };
  const editor = await open(repository, {
    load: () => [{ categoryCode: lesson.code, description: "Текст", links: [], documents: [] }],
    remove: fail,
  });
  editor.setTitle("Занятия");
  editor.setLinks(0, ["123"]);
  await editor.save();
  assert.equal(editor.hasSavedDraft, true);
  assert.match(editor.notice, /копию из браузера/);
  assert.equal((await editor.submit()).status, "submitted");
  const second = await open(repository, { load: fail, remove: fail });
  assert.match(second.notice, /прежний черновик/);
  second.selectCategory(seminar);
  await second.save();
  await second.discard();
  assert.equal(await repository.loadDraft(), null);
});

test("titles are optional for drafts, survive reopening and are required at submission", async () => {
  const repository = makeRepository();
  const editor = await open(repository);
  editor.selectCategory(lesson);
  editor.describe(0, "Занятие");
  editor.setLinks(0, ["123"]);
  editor.setTitle("   ");
  await editor.save();
  assert.equal(editor.title, "");
  await assert.rejects(editor.submit(), /название заявки/);
  editor.setTitle("  Осень  ");
  assert.equal(editor.hasUnsavedChanges, true);
  await editor.save();
  assert.equal(editor.title, "Осень");
  assert.equal(editor.hasUnsavedChanges, false);
  const reopened = await open(repository);
  assert.equal(reopened.title, "Осень");
  reopened.setTitle("Зима");
  assert.equal(reopened.hasUnsavedChanges, true);
  assert.equal((await reopened.submit()).title, "Зима");
  assert.equal(reopened.title, "");
  assert.equal(reopened.hasUnsavedChanges, false);
  reopened.selectCategory(lesson);
  reopened.setTitle("Лето");
  await reopened.save();
  await reopened.discard();
  assert.equal(reopened.title, "");
});

test("edits use the current version, preserve the original and allow retry after an error", async () => {
  const original = {
    id: 3, revision: "v1", title: "Осень", status: "rejected",
    achievements: [{ categoryCode: "1005", description: "Старое", links: ["123"], documents: [{ id: 4, size: 3 }] }],
  };
  const snapshot = structuredClone(original);
  const replacement = file("new.pdf");
  let writes = 0;
  const api = {
    async updateApplication(id, revision, title, items) {
      assert.deepEqual([id, revision, title], [3, "v1", "Зима"]);
      assert.deepEqual(items, [{
        categoryCode: "1005", description: "Новое", links: ["456"], documents: [], files: [replacement],
      }]);
      if (++writes === 1) throw new Error("Сбой");
      return { ...original, revision: "v2", title };
    },
  };
  for (const status of ["submitted", "on_work", "rejected"]) {
    assert.doesNotThrow(() => createApplicationEditor({ ...original, status }, api));
  }
  assert.throws(() => createApplicationEditor({ ...original, status: "approved" }, api));
  assert.throws(() => createApplicationEditor({ ...original, title: undefined }, api));

  const editor = createApplicationEditor(original, api);
  await assert.rejects(editor.save(" "), /название заявки/);
  editor.removeDocument(0, 0);
  editor.setLinks(0, []);
  await assert.rejects(editor.save("Зима"), error => error instanceof AchievementError && error.index === 0);
  editor.describe(0, "Новое");
  editor.setLinks(0, ["456"]);
  editor.setFiles(0, [replacement]);
  await assert.rejects(editor.save("Зима"), /Сбой/);
  assert.equal((await editor.save(" Зима ")).title, "Зима");
  assert.equal(writes, 2);
  assert.deepEqual(original, snapshot);
});

test("cards keep their identity across save, category change and deleting a duplicate", async () => {
  const editor = await open(makeRepository());
  editor.selectCategory(lesson);
  editor.selectCategory(lesson);
  const second = editor.achievements[1];
  editor.selectCategory(seminar, 1);
  await editor.save();
  editor.removeAchievement(0);
  assert.equal(editor.achievements[0], second);
  assert.equal(second.categoryCode, seminar.code);
});
