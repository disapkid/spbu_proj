import assert from "node:assert/strict";
import test from "node:test";
import { createPortalApi } from "../.build/infrastructure/api.js";
import { mountCategoryPicker } from "../.build/presentation/category-picker.js";

test("the catalog comes from the authenticated API, while autocomplete sends the full query", async t => {
  const paths = [];
  const category = { code: "1005", name: "", descriptionHint: "Сведения о ВКР" };
  t.mock.method(globalThis, "fetch", async (path, options) => {
    paths.push(path);
    assert.equal(options.headers.get("Authorization"), "Bearer test-token");
    return Response.json([category]);
  });
  const api = createPortalApi({ userId: "u", token: "test-token" }, assert.fail);
  assert.deepEqual(await api.searchCategories(""), [category]);
  assert.deepEqual(await api.searchCategories(""), [category]);
  assert.deepEqual(await api.searchCategories("1005 ВКР"), [category]);
  assert.deepEqual(paths, [
    "/api/v1/achievement-categories",
    "/api/v1/achievement-categories?q=1005+" + encodeURIComponent("ВКР"),
  ]);
});

test("a failed catalog request is retried on the next load", async t => {
  let response = Response.json({ message: "Ошибка каталога" }, { status: 500 });
  t.mock.method(globalThis, "fetch", async () => response);
  const api = createPortalApi({ userId: "u", token: "test-token" }, assert.fail);
  await assert.rejects(api.searchCategories(""), /Ошибка каталога/);
  response = Response.json([]);
  assert.deepEqual(await api.searchCategories(""), []);
});

test("Enter confirms the exact code before the autocomplete response arrives", async t => {
  const dialog = Object.assign(new EventTarget(), {
    querySelectorAll: () => [],
    showModal() { this.open = true; },
    close() { this.open = false; },
  });
  const search = new EventTarget();
  const results = Object.assign(new EventTarget(), { replaceChildren() {} });
  const feedback = new EventTarget();
  const controls = {
    "category-dialog": dialog, "category-query": search, "category-results": results, "category-feedback": feedback,
  };
  for (const name of ["HTMLDialogElement", "HTMLInputElement", "HTMLDivElement", "HTMLSpanElement"]) {
    globalThis[name] = EventTarget;
    t.after(() => { delete globalThis[name]; });
  }
  globalThis.document = { getElementById: id => controls[id], activeElement: search };
  t.after(() => { delete globalThis.document; });

  const category = { code: "7006.1", name: "Категория", descriptionHint: "Подсказка" };
  const { promise, resolve } = Promise.withResolvers();
  const selections = [];
  const open = mountCategoryPicker(
    () => promise,
    code => code === category.code ? category : undefined,
    (item, index) => selections.push([item, index]),
  );
  open(2);
  search.value = " 7006.1 ";
  search.dispatchEvent(new Event("input"));
  search.dispatchEvent(Object.assign(new Event("keydown"), { key: "Enter" }));
  assert.deepEqual(selections, [[category, 2]]);
  assert.equal(dialog.open, false);
  resolve([]);
  await promise;
  assert.deepEqual(selections, [[category, 2]]);
});
