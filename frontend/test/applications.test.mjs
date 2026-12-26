import assert from "node:assert/strict";
import test from "node:test";
import { createApplicationUseCases } from "../.build/application/applications.js";
import { formatApplicationDate } from "../.build/presentation/applications-handler.js";
import { workspaceLayout } from "../.build/presentation/layout.js";

test("only teachers get the new application form and its navigation", () => {
  const admin = workspaceLayout(true);
  const teacher = workspaceLayout(false);
  for (const control of ['data-nav="form"', 'id="topbar-cta"', 'id="application-form"',
    'id="add-achievement"', 'id="category-dialog"', 'id="category-query"', 'id="save-draft"',
    'id="remove-achievement-dialog"', 'id="confirm-remove"']) {
    assert.equal(admin.includes(control), false);
    assert.equal(teacher.includes(control), true);
  }
  assert.doesNotMatch(admin, /Мои заявки/);
  assert.match(admin, /data-filter="on_work"/);
  assert.match(admin, /id="review-application"/);
  assert.doesNotMatch(teacher, /id="(submit-application|app-title|app-summary|documents)"/);
  assert.match(teacher, /<dialog id="category-dialog" aria-labelledby="category-heading">/);
  assert.match(teacher, /<label for="category-query">/);
  assert.match(teacher, /<dialog id="remove-achievement-dialog" aria-labelledby="remove-heading" aria-describedby="remove-message">/);
  assert.match(teacher, /<button [^>]*data-dismiss autofocus>Отмена<\/button>/);
  assert.match(teacher, /Сохранить черновик/);
});

test("application dates show the day, Russian month name and year", () => {
  assert.equal(formatApplicationDate("2026-12-11"), "11 декабря 2026");
  assert.equal(formatApplicationDate("2027-01-01"), "1 января 2027");
  assert.equal(formatApplicationDate(null), "—");
});

test("submission passes the normalized form fields to the repository", async () => {
  const document = new File(["proposal"], "proposal.pdf", { type: "application/pdf" });
  const draft = {
    title: "Lab Grant",
    summary: "New equipment",
    documents: [document],
  };
  const submitted = {
    id: 1,
    title: draft.title,
    summary: draft.summary,
    department: "Test Department",
    status: "submitted",
    date: "2026-12-05",
    story: [],
    documents: [document],
  };
  const applications = createApplicationUseCases({
    async list() {
      return [];
    },
    async create(received) {
      assert.deepEqual(received, draft);
      return submitted;
    },
  });

  assert.equal(await applications.submit({
    title: " Lab Grant ",
    summary: " New equipment ",
    documents: [document],
  }), submitted);
});
