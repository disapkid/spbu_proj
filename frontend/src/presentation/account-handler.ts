import { mountAttachmentField } from "./attachment-field.js";
import type { FacultyProfile } from "../domain/faculty-profile.js";
import { getElement } from "./dom.js";

export function mountAccount(
  profile: FacultyProfile,
  signOut: () => void,
  readAvatar: () => Promise<Blob | null>,
  uploadAvatar: (file: File) => Promise<void>,
): void {
  for (const [field, value] of Object.entries(profile)) {
    document.querySelectorAll(`[data-profile="${field}"]`).forEach((element) => {
      element.textContent = value || "—";
    });
  }

  const portrait = getElement("faculty-portrait", HTMLImageElement);
  const sidebarPortrait = getElement("sidebar-portrait", HTMLImageElement);
  const form = getElement("avatar-form", HTMLFormElement);
  const avatar = mountAttachmentField("avatar");
  const status = getElement("avatar-feedback", HTMLParagraphElement);
  const submit = form.querySelector<HTMLButtonElement>('button[type="submit"]')!;
  let preview: string | undefined;
  function showAvatar(image: Blob): void {
    if (preview) URL.revokeObjectURL(preview);
    preview = URL.createObjectURL(image);
    for (const element of [portrait, sidebarPortrait]) {
      element.src = preview;
      element.hidden = false;
    }
    document.querySelectorAll<HTMLElement>('[data-profile="initials"]').forEach(element => { element.hidden = true; });
  }

  void readAvatar().then(image => {
    if (image && !preview) showAvatar(image);
  }).catch(() => {
    if (!status.textContent) status.textContent = "Не удалось получить сохранённый аватар.";
  });

  form.addEventListener("submit", async event => {
    event.preventDefault();
    if (submit.disabled) return;
    const [file] = avatar.getFiles();
    if (!file) {
      status.textContent = "Выберите или перетащите изображение.";
      return;
    }
    if (!/\.(jpe?g|png)$/i.test(file.name) || !file.size || file.size > 40_000_000) {
      status.textContent = "Выберите файл PNG или JPEG размером до 40 МБ.";
      return;
    }
    avatar.setDisabled(true);
    submit.disabled = true;
    status.textContent = "Загружаем…";
    try {
      await uploadAvatar(file);
      showAvatar(file);
      status.textContent = "Аватар сохранён.";
      avatar.clear();
    } catch (error) {
      status.textContent = error instanceof Error ? error.message : "Не удалось загрузить аватар.";
    } finally {
      avatar.setDisabled(false);
      submit.disabled = false;
    }
  });
  getElement("signout-btn", HTMLButtonElement).addEventListener("click", signOut);
}
