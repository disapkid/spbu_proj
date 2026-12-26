import assert from "node:assert/strict";
import test from "node:test";
import { AchievementError } from "../.build/application/drafts.js";
import { mountDisclosure, showFormError } from "../.build/presentation/achievement-card.js";

function disclosure(expanded) {
  const button = Object.assign(new EventTarget(), {
    nextElementSibling: {},
    querySelector: () => null,
    getAttribute(name) { return this[name]; },
    setAttribute(name, value) { this[name] = value; },
    focus() { this.focused = true; },
    click() { this.dispatchEvent(new Event("click")); },
  });
  mountDisclosure(button, expanded);
  return button;
}

test("quickly toggling the card preserves the independent state of its nested disclosures", () => {
  const card = disclosure(false);
  const description = disclosure(true);
  const hint = disclosure(false);
  assert.equal(card.nextElementSibling.inert, true);
  card.click();
  hint.click();
  description.click();
  card.click();
  card.click();
  assert.equal(card["aria-expanded"], "true");
  assert.equal(card.nextElementSibling.inert, false);
  assert.equal(description["aria-expanded"], "false");
  assert.equal(description.nextElementSibling.inert, true);
  assert.equal(hint["aria-expanded"], "true");
  assert.equal(hint.nextElementSibling.inert, false);
});

test("long categories restore the two-line clamp after a reversal and immediately with reduced motion", async t => {
  let motion = true;
  globalThis.matchMedia = () => ({ matches: motion });
  t.after(() => { delete globalThis.matchMedia; });
  const heading = disclosure(true);
  const classes = new Set();
  let active;
  heading.querySelector = () => ({
    classList: { add: name => classes.add(name), remove: name => classes.delete(name) },
    get offsetHeight() {
      if (active) return 60;
      return heading["aria-expanded"] === "true" || classes.has("resizing") ? 90 : 40;
    },
    getAnimations: () => active ? [active] : [],
    animate({ maxHeight }) {
      const { promise, resolve, reject } = Promise.withResolvers();
      active = { maxHeight, finished: promise, cancel() { active = null; reject(); }, finish() { active = null; resolve(); } };
      return active;
    },
  });
  heading.click();
  assert.deepEqual(active.maxHeight, ["90px", "40px"]);
  heading.click();
  assert.deepEqual(active.maxHeight, ["60px", "90px"]);
  heading.click();
  await Promise.resolve();
  assert.deepEqual(active.maxHeight, ["60px", "40px"]);
  assert.ok(classes.has("resizing"));
  active.finish();
  await Promise.resolve();
  assert.equal(classes.has("resizing"), false);
  motion = false;
  heading.click();
  heading.click();
  assert.equal(active, null);
  assert.equal(classes.has("resizing"), false);
});

test("validation makes the affected card and its description accessible before focusing the heading", () => {
  const heading = disclosure(false);
  const description = disclosure(false);
  const body = { prepend(message) { this.message = message; } };
  const card = {
    querySelector: selector => ({
      button: heading, ".achievement-description > button": description, ".achievement-body": body,
    })[selector],
  };
  const error = new AchievementError(1, "Добавьте описание.");
  const message = { hidden: true };
  showFormError(error, message, {}, { children: [null, card] });
  assert.equal(heading.nextElementSibling.inert, false);
  assert.equal(description.nextElementSibling.inert, false);
  assert.equal(heading.focused, true);
  assert.equal(body.message.textContent, error.message);
  assert.equal(message.hidden, false);
});
