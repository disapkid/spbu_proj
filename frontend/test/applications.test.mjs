import assert from "node:assert/strict";
import test from "node:test";
import { createApplicationUseCases } from "../dist/application/applications.js";
import { createInMemoryApplicationRepository } from "../dist/infrastructure/in-memory-application-repository.js";

test("submission passes the normalized form fields to the repository", async () => {
  const draft = { title: "Lab Grant", email: "faculty@example.org", summary: "New equipment" };
  const submitted = {
    id: 1,
    title: draft.title,
    summary: draft.summary,
    department: "Test Department",
    status: "Submitted",
    date: "Dec 5, 2026",
    story: [],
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
    email: " faculty@example.org ",
    summary: " New equipment ",
  }), submitted);
});

test("the demo repository assigns the profile department and retains existing application data", async () => {
  const profile = { name: "Test Faculty", department: "Test Department" };
  const applications = createApplicationUseCases(createInMemoryApplicationRepository(profile));
  const initial = await applications.list();

  const submitted = await applications.submit({
    title: "Workshop Grant",
    email: "faculty@example.org",
    summary: "New materials",
  });

  assert.equal(submitted.department, profile.department);
  assert.equal(submitted.status, "Submitted");
  assert.equal(submitted.story[0].note, `Автор заявки — ${profile.name}`);
  assert.equal(initial.some(({ id }) => id === submitted.id), false);
  assert.deepEqual(await applications.list(), [submitted, ...initial]);
});
