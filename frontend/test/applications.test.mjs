import assert from "node:assert/strict";
import test from "node:test";
import { createApplicationUseCases } from "../.build/application/applications.js";
import { applicationLabel, applicationRowDelay, formatApplicationDate } from "../.build/presentation/applications-handler.js";
import { workspaceLayout } from "../.build/presentation/layout.js";

test("only teachers get the new application form and its navigation", () => {
  const admin = workspaceLayout(true);
  const teacher = workspaceLayout(false);
  for (const control of ['data-nav="form"', 'id="topbar-cta"', 'id="application-form"',
    'id="application-title"', 'id="edit-application"', 'id="application-edit"', 'id="edit-title"',
    'id="add-achievement"', 'id="category-dialog"', 'id="category-query"', 'id="save-draft"', 'id="submit-application"',
    'id="remove-achievement-dialog"', 'id="confirm-remove"', 'id="discard-draft"', 'id="discard-draft-dialog"',
    'id="confirm-discard"', 'id="leave-edit-dialog"', 'id="confirm-leave"']) {
    assert.equal(admin.includes(control), false);
    assert.equal(teacher.includes(control), true);
  }
  assert.doesNotMatch(admin, /Мои заявки/);
  assert.match(admin, /data-filter="on_work"/);
  assert.match(admin, /id="review-application"/);
  assert.match(admin, /<th scope="col">Автор<\/th>/);
  assert.match(teacher, /<label for="application-title">Название заявки<\/label>/);
  for (const layout of [teacher, admin]) {
    assert.doesNotMatch(layout, /id="(app-title|app-summary|documents|start-edit|story-documents)"/);
    assert.match(layout, /id="story-achievements"/);
  }
  assert.match(teacher, /<dialog id="category-dialog" aria-labelledby="category-heading">/);
  assert.match(teacher, /<label for="category-query">/);
  assert.match(teacher, /id="discard-draft" [^>]*aria-haspopup="dialog"/);
  for (const [id, key] of [["remove-achievement", "remove"], ["discard-draft", "discard"], ["leave-edit", "leave"]]) {
    const dialog = teacher.match(new RegExp(`<dialog [^>]*id="${id}-dialog"[^>]*>.*?</dialog>`, "s"))[0];
    assert.ok(dialog.includes(`aria-labelledby="${key}-heading" aria-describedby="${key}-message"`));
    assert.ok(dialog.includes(`id="${key}-heading"`));
    assert.ok(dialog.includes(`id="${key}-message"`));
    assert.match(dialog, /<button [^>]*data-dismiss autofocus>Отмена<\/button>/);
    assert.ok(dialog.includes(`id="confirm-${key}" data-confirm`));
  }
  assert.match(teacher, /Сохранить черновик/);
});

test("application dates show the day, Russian month name and year", () => {
  assert.equal(formatApplicationDate("2026-12-11"), "11 декабря 2026");
  assert.equal(formatApplicationDate("2027-01-01"), "1 января 2027");
  assert.equal(formatApplicationDate(null), "—");
});

test("application rows start in sequence without delaying long lists", () => {
  assert.deepEqual([0, 1, 3, 4, 5, 999].map(applicationRowDelay), [0, 40, 120, 160, 160, 160]);
});

test("history passes the status filter and preserves each achievement's attachments", async () => {
  const submitted = {
    id: 1, department: "Test Department", status: "submitted", date: "2026-12-05", story: [],
    achievements: [
      { categoryCode: "1005", description: "Report", links: [], documents: [{ id: 5, name: "report.pdf", size: 20 }] },
      { categoryCode: "1025", description: "Conference", links: ["1-2"], documents: [] },
    ],
  };
  const applications = createApplicationUseCases({
    async list(filter) {
      assert.equal(filter, "submitted");
      return [submitted];
    },
  });
  assert.deepEqual(await applications.list("submitted"), [submitted]);
});

test("only the author sees the personal title and old applications retain the number", () => {
  const app = { id: 42, title: "Осень" };
  assert.equal(applicationLabel(app, false), "Осень · № 42");
  assert.equal(applicationLabel(app, true), "Заявка № 42");
  assert.equal(applicationLabel({ id: 42, title: "" }, false), "Заявка № 42");
});
