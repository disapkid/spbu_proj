export function mountDialog(dialog: HTMLDialogElement) {
  function open(): void {
    dialog.inert = false;
    dialog.showModal();
  }

  function close(afterClose?: () => void): void {
    if (!dialog.open) return;
    // Release focus immediately and keep the fading dialog out of the tab order.
    dialog.close();
    dialog.inert = true;
    afterClose?.();
  }

  dialog.addEventListener("cancel", event => {
    event.preventDefault();
    close();
  });
  dialog.querySelectorAll("[data-dismiss]").forEach(button => {
    button.addEventListener("click", () => close());
  });
  return { open, close };
}
