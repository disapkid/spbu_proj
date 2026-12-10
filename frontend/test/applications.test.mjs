import assert from "node:assert/strict";
import test from "node:test";
import { createApplicationUseCases } from "../dist/application/applications.js";
import { createInMemoryApplicationRepository } from "../dist/infrastructure/in-memory-application-repository.js";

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
    status: "Submitted",
    date: "Dec 5, 2026",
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

test("the demo repository assigns the profile department and retains existing application data", async () => {
  const profile = { name: "Test Faculty", department: "Test Department" };
  const applications = createApplicationUseCases(createInMemoryApplicationRepository(profile));
  const initial = await applications.list();
  const document = new File(["supporting document"], "support.pdf", { type: "application/pdf" });
  const documents = [document];

  const submitted = await applications.submit({
    title: "Workshop Grant",
    summary: "New materials",
    documents,
  });

  documents.pop();
  assert.equal(submitted.department, profile.department);
  assert.equal(submitted.status, "Submitted");
  assert.equal(submitted.story[0].note, `Автор заявки — ${profile.name}`);
  assert.equal(initial.some(({ id }) => id === submitted.id), false);
  assert.deepEqual(submitted.documents, [document]);
  assert.equal(await submitted.documents[0].text(), "supporting document");
  assert.deepEqual(await applications.list(), [submitted, ...initial]);
});
