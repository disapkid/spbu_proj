import assert from "node:assert/strict";
import test from "node:test";
import { createDraftEditor, InvalidDraftError } from "../.build/application/drafts.js";
import { achievementCategories } from "../.build/domain/achievement-category.js";

const [lesson, seminar] = achievementCategories;

function makeRepository() {
  let saved = null;
  return {
    load: () => saved,
    save: draft => { saved = draft; },
    remove: () => { saved = null; },
  };
}

test("a draft can contain several achievements including repeated categories and empty descriptions", () => {
  const repository = makeRepository();
  const editor = createDraftEditor(repository);
  editor.restore();
  assert.equal(editor.hasSavedDraft, false);
  assert.throws(() => editor.save(), /Добавьте хотя бы одно достижение/);
  assert.equal(repository.load(), null);

  editor.selectCategory(lesson);
  editor.describe(0, "Открытое занятие");
  editor.selectCategory(lesson);
  editor.selectCategory(seminar);
  editor.describe(2, "Научный семинар");
  editor.save();
  assert.equal(editor.hasSavedDraft, true);
  assert.deepEqual(repository.load(), {
    status: "draft",
    achievements: [
      { categoryCode: lesson.code, description: "Открытое занятие" },
      { categoryCode: lesson.code, description: "" },
      { categoryCode: seminar.code, description: "Научный семинар" },
    ],
  });
});

test("changing a category keeps the text and editing one item leaves the others and saved copy intact", () => {
  const repository = makeRepository();
  const editor = createDraftEditor(repository);
  editor.selectCategory(lesson);
  editor.describe(0, "Текст");
  editor.selectCategory(seminar);
  editor.describe(1, "Второе");
  editor.save();

  const reopened = createDraftEditor(repository);
  reopened.restore();
  reopened.selectCategory(seminar, 0);
  assert.equal(reopened.achievements[0].description, "Текст");
  reopened.describe(0, "Уточнение");
  assert.equal(reopened.achievements[1].description, "Второе");
  reopened.removeAchievement(1);
  assert.deepEqual(repository.load().achievements, editor.achievements);
  reopened.save();
  assert.deepEqual(repository.load().achievements, [{ categoryCode: seminar.code, description: "Уточнение" }]);
  reopened.discard();
  assert.equal(reopened.hasSavedDraft, false);
  assert.deepEqual(reopened.achievements, []);
  assert.equal(repository.load(), null);
});

test("the unsaved indicator clears when the editor returns to the saved content", () => {
  const editor = createDraftEditor(makeRepository());
  editor.restore();
  assert.equal(editor.hasUnsavedChanges, false);
  editor.selectCategory(lesson);
  assert.equal(editor.hasUnsavedChanges, true);
  editor.describe(0, "Текст");
  editor.save();
  assert.equal(editor.hasUnsavedChanges, false);

  editor.selectCategory(lesson, 0);
  assert.equal(editor.hasUnsavedChanges, false);
  editor.selectCategory(seminar, 0);
  assert.equal(editor.hasUnsavedChanges, true);
  editor.selectCategory(lesson, 0);
  assert.equal(editor.hasUnsavedChanges, false);
  editor.describe(0, "Новый текст");
  assert.equal(editor.hasUnsavedChanges, true);
  editor.describe(0, "Текст");
  assert.equal(editor.hasUnsavedChanges, false);
  editor.selectCategory(lesson);
  assert.equal(editor.hasUnsavedChanges, true);
  editor.removeAchievement(1);
  assert.equal(editor.hasUnsavedChanges, false);
  editor.removeAchievement(0);
  assert.equal(editor.hasUnsavedChanges, true);
  editor.discard();
  assert.equal(editor.hasUnsavedChanges, false);
});

test("a stale tab does not overwrite or delete newer edits", () => {
  const repository = makeRepository();
  const first = createDraftEditor(repository);
  first.selectCategory(lesson);
  first.save();
  const second = createDraftEditor(repository);
  second.restore();
  second.describe(0, "Второй вариант");
  first.describe(0, "Первый вариант");
  first.save();
  assert.throws(() => second.save(), /другой вкладке/);
  assert.throws(() => second.discard(), /другой вкладке/);
  assert.equal(second.achievements[0].description, "Второй вариант");
  assert.equal(repository.load().achievements[0].description, "Первый вариант");
});

test("a failed save preserves edits for retry and does not report a saved draft", () => {
  const repository = makeRepository();
  const save = repository.save;
  repository.save = () => { throw new Error("Ошибка записи"); };
  const editor = createDraftEditor(repository);
  editor.selectCategory(lesson);
  editor.describe(0, "Текст");
  assert.throws(() => editor.save(), /Ошибка записи/);
  assert.equal(editor.hasSavedDraft, false);
  repository.save = save;
  editor.save();
  assert.equal(repository.load().achievements[0].description, "Текст");
});

test("only an explicit discard clears a damaged draft and allows starting over", () => {
  const repository = makeRepository();
  const load = repository.load;
  repository.load = () => { throw new InvalidDraftError(); };
  repository.remove = () => { repository.load = load; };
  const editor = createDraftEditor(repository);
  assert.throws(() => editor.restore(), InvalidDraftError);
  editor.selectCategory(lesson);
  assert.throws(() => editor.save(), InvalidDraftError);
  editor.discard();
  assert.deepEqual(editor.achievements, []);
  editor.selectCategory(seminar);
  editor.save();
  assert.equal(repository.load().achievements[0].categoryCode, seminar.code);
});
