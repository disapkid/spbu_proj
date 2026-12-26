export function mountDialog(dialog: HTMLDialogElement, canDismiss = () => true) {
  function open(): void {
    if (dialog.open) return;
    dialog.inert = false;
    dialog.showModal();
  }

  function close(afterClose?: () => void): void {
    if (!dialog.open || dialog.inert) return;
    dialog.inert = true;
    // Keep the backdrop until the exit transition ends, including in browsers without overlay transitions.
    const fade = dialog.getAnimations?.().find(animation =>
      "transitionProperty" in animation && animation.transitionProperty === "opacity");
    const finish = () => {
      dialog.close();
      afterClose?.();
    };
    if (fade) void fade.finished.then(finish, finish);
    else finish();
  }

  function dismiss(): void {
    if (dialog.open && !dialog.inert && canDismiss()) close();
  }
  dialog.addEventListener("cancel", event => {
    event.preventDefault();
    dismiss();
  });
  dialog.querySelectorAll("[data-dismiss]").forEach(button => button.addEventListener("click", dismiss));
  return { open, close };
}

export function mountConfirmation(element: HTMLDialogElement) {
  const dialog = mountDialog(element);
  const confirm = element.querySelector<HTMLButtonElement>("[data-confirm]")!;
  return (onConfirm: () => void) => {
    confirm.onclick = () => dialog.close(onConfirm);
    dialog.open();
  };
}
