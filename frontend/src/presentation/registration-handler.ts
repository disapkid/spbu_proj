import { getElement } from "./dom.js";

export function mountRegistration() {
  const form = getElement("register-form", HTMLFormElement);
  const name = getElement("register-name", HTMLInputElement);
  const surname = getElement("register-surname", HTMLInputElement);
  const password = getElement("register-password", HTMLInputElement);
  const confirmation = getElement("register-password-confirmation", HTMLInputElement);
  const status = getElement("register-status", HTMLParagraphElement);

  function clearFeedback(): void {
    for (const field of [name, surname, confirmation]) {
      field.setCustomValidity("");
    }
    status.textContent = "";
  }

  function reset(): void {
    form.reset();
    clearFeedback();
  }

  form.addEventListener("input", clearFeedback);

  form.addEventListener("submit", (event) => {
    event.preventDefault();
    name.setCustomValidity(name.value.trim() ? "" : "Введите имя.");
    surname.setCustomValidity(surname.value.trim() ? "" : "Введите фамилию.");
    confirmation.setCustomValidity(password.value === confirmation.value ? "" : "Пароли не совпадают.");
    if (form.reportValidity()) {
      reset();
      status.textContent = "Регистрация пока недоступна. Данные формы не отправлены.";
    }
  });

  return { reset };
}
