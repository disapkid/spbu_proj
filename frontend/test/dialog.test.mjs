import assert from "node:assert/strict";
import test from "node:test";
import { mountConfirmation, mountDialog } from "../.build/presentation/dialog.js";

function dialogElements() {
  const dismiss = new EventTarget();
  const confirm = {};
  const calls = [];
  const dialog = Object.assign(new EventTarget(), {
    open: false,
    showModal() {
      this.open = true;
    },
    querySelectorAll: selector => selector === "[data-dismiss]" ? [dismiss] : [],
    querySelector: selector => selector === "[data-confirm]" ? confirm : null,
    close() {
      this.open = false;
      calls.push("close");
    },
  });
  return { dialog, dismiss, confirm, calls };
}

function makeDialog() {
  const { dialog, dismiss, calls } = dialogElements();
  const controls = mountDialog(dialog);
  controls.open();
  return { dialog, dismiss, calls, ...controls };
}

test("selection runs immediately after the native close so the next field can take focus", () => {
  const { close, calls } = makeDialog();
  close(() => calls.push("select"));
  assert.deepEqual(calls, ["close", "select"]);
});

test("a fading dialog is inert and does not confirm twice", () => {
  const { dialog, close, calls } = makeDialog();
  close(() => calls.push("confirm"));
  assert.equal(dialog.inert, true);
  close(() => calls.push("repeat"));
  assert.deepEqual(calls, ["close", "confirm"]);
});

test("cancel and dismiss close without confirmation, even after reopening", () => {
  const { dialog, dismiss, calls, open } = makeDialog();
  const cancel = new Event("cancel", { cancelable: true });
  dialog.dispatchEvent(cancel);
  assert.equal(cancel.defaultPrevented, true);
  assert.deepEqual(calls, ["close"]);

  open();
  assert.equal(dialog.inert, false);
  dismiss.dispatchEvent(new Event("click"));
  assert.deepEqual(calls, ["close", "close"]);
});

test("only explicit confirmation runs the latest action once, after the exit transition", async () => {
  const { dialog, dismiss, confirm, calls } = dialogElements();
  const ask = mountConfirmation(dialog);
  ask(assert.fail);
  dismiss.dispatchEvent(new Event("click"));
  ask(assert.fail);
  dialog.dispatchEvent(new Event("cancel", { cancelable: true }));
  assert.deepEqual(calls, ["close", "close"]);

  const fade = Promise.withResolvers();
  dialog.getAnimations = () => [{ transitionProperty: "opacity", finished: fade.promise }];
  ask(() => calls.push("discard"));
  confirm.onclick();
  confirm.onclick();
  dialog.dispatchEvent(new Event("cancel", { cancelable: true }));
  assert.equal(dialog.inert, true);
  assert.equal(dialog.open, true);
  assert.deepEqual(calls, ["close", "close"]);
  fade.resolve();
  await fade.promise;
  assert.deepEqual(calls, ["close", "close", "close", "discard"]);
});

test("cancelling a running transition still closes the dialog and releases focus", async () => {
  const { dialog, close, calls } = makeDialog();
  const fade = Promise.withResolvers();
  dialog.getAnimations = () => [{ transitionProperty: "opacity", finished: fade.promise }];
  close(() => calls.push("select"));
  fade.reject(new Error("Motion disabled"));
  await assert.rejects(fade.promise);
  assert.equal(dialog.open, false);
  assert.deepEqual(calls, ["close", "select"]);
});
