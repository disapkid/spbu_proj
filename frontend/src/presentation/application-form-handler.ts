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
  const attachments = mountAttachmentField();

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

    submitButton.disabled = true;
    submitButton.textContent = "Отправляем…";
    attachments.setDisabled(true);
    form.setAttribute("aria-busy", "true");

    let application: Application;
    try {
      application = await submitApplication({
        title: title.value,
        summary: summary.value,
        documents: attachments.getFiles(),
      });
    } catch {
      errorMessage.textContent = "Не удалось подать заявку. Попробуйте ещё раз.";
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
