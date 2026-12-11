import type { ApplicationDraft } from "../application/applications.js";
import type { Application } from "../domain/application.js";
import { mountAttachmentField } from "./attachment-field.js";
import { getElement } from "./dom.js";

export function mountApplicationForm(
  submitApplication: (draft: ApplicationDraft) => Promise<Application>,
  onSubmitted: (application: Application) => void,
): void {
  const form = getElement("application-form", HTMLFormElement);
  const title = getElement("app-title", HTMLInputElement);
  const summary = getElement("app-summary", HTMLTextAreaElement);
  const submitButton = getElement("submit-application", HTMLButtonElement);
  const errorMessage = getElement("application-error", HTMLParagraphElement);
  const attachments = mountAttachmentField("documents");

  for (const field of [title, summary]) {
    field.addEventListener("input", () => field.setCustomValidity(""));
  }

  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (submitButton.disabled) {
      return;
    }

    errorMessage.hidden = true;
    title.setCustomValidity(title.value.trim() ? "" : "Введите название заявки.");
    summary.setCustomValidity(summary.value.trim() ? "" : "Добавьте краткое описание заявки.");
    if (!form.reportValidity()) {
      return;
    }

    const files = attachments.getFiles();
    if (files.some(file => !file.size || file.size > 10 * 1024 ** 2) ||
        files.reduce((total, file) => total + file.size, 0) > 25 * 1024 ** 2) {
      errorMessage.textContent = "Каждый файл должен быть непустым и до 10 МиБ, все вложения вместе — до 25 МиБ.";
      errorMessage.hidden = false;
      return;
    }
    submitButton.disabled = true;
    submitButton.textContent = "Отправляем…";
    attachments.setDisabled(true);
    form.setAttribute("aria-busy", "true");

    let application: Application;
    try {
      application = await submitApplication({
        title: title.value,
        summary: summary.value,
        documents: files,
      });
    } catch (error) {
      errorMessage.textContent = error instanceof Error ? error.message : "Не удалось подать заявку.";
      errorMessage.hidden = false;
      return;
    } finally {
      submitButton.disabled = false;
      submitButton.textContent = "Подать заявку";
      attachments.setDisabled(false);
      form.removeAttribute("aria-busy");
    }

    form.reset();
    attachments.clear();
    onSubmitted(application);
  });
}
