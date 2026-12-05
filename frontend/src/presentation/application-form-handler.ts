import type { Application, ApplicationDraft } from "../domain/application.js";
import { getElement } from "./dom.js";

export function mountApplicationForm(
  facultyEmail: string,
  submitApplication: (draft: ApplicationDraft) => Promise<Application>,
  onSubmitted: (application: Application) => void,
): void {
  const form = getElement("application-form", HTMLFormElement);
  const title = getElement("app-title", HTMLInputElement);
  const email = getElement("app-email", HTMLInputElement);
  const summary = getElement("app-summary", HTMLTextAreaElement);
  const confirmation = getElement("app-confirmation", HTMLInputElement);
  const submitButton = getElement("submit-application", HTMLButtonElement);
  const errorMessage = getElement("application-error", HTMLParagraphElement);
  email.defaultValue = facultyEmail;

  for (const field of [title, email, summary, confirmation]) {
    field.addEventListener("input", () => field.setCustomValidity(""));
  }

  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (submitButton.disabled) {
      return;
    }

    errorMessage.hidden = true;
    title.setCustomValidity(title.value.trim() ? "" : "Введите название заявки.");
    email.setCustomValidity(email.value.trim() && !email.validity.typeMismatch
      ? ""
      : "Укажите действительный адрес рабочей почты.");
    summary.setCustomValidity(summary.value.trim() ? "" : "Добавьте краткое описание заявки.");
    confirmation.setCustomValidity(confirmation.checked ? "" : "Подтвердите подачу заявки на рассмотрение.");
    if (!form.reportValidity()) {
      return;
    }

    submitButton.disabled = true;
    submitButton.textContent = "Отправляем…";
    form.setAttribute("aria-busy", "true");

    let application: Application;
    try {
      application = await submitApplication({ title: title.value, email: email.value, summary: summary.value });
    } catch {
      errorMessage.textContent = "Не удалось подать заявку. Попробуйте ещё раз.";
      errorMessage.hidden = false;
      return;
    } finally {
      submitButton.disabled = false;
      submitButton.textContent = "Подать заявку";
      form.removeAttribute("aria-busy");
    }

    form.reset();
    onSubmitted(application);
  });
}
