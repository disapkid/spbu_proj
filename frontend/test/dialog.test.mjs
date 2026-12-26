import assert from "node:assert/strict";
import test from "node:test";
import { mountDialog } from "../.build/presentation/dialog.js";

function makeDialog() {
  const dismiss = new EventTarget();
  const calls = [];
  const dialog = Object.assign(new EventTarget(), {
    open: false,
    showModal() {
      this.open = true;
    },
    querySelectorAll: selector => selector === "[data-dismiss]" ? [dismiss] : [],
    close() {
      this.open = false;
      calls.push("close");
    },
  });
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
