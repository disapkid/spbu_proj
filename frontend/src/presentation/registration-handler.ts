import { LoginTakenError, passwordProblem, validPersonName, validWorkEmail, type Registration } from "../domain/registration.js";
import { getElement } from "./dom.js";

export function mountRegistration(checkLogin: (login: string) => Promise<void>, register: (fields: Registration) => Promise<unknown>) {
  const form = getElement("register-form", HTMLFormElement);
  const login = getElement("register-login", HTMLInputElement);
  const email = getElement("register-email", HTMLInputElement);
  const name = getElement("register-name", HTMLInputElement);
  const surname = getElement("register-surname", HTMLInputElement);
  const password = getElement("register-password", HTMLInputElement);
  const confirmation = getElement("register-password-confirmation", HTMLInputElement);
  const status = getElement("register-status", HTMLParagraphElement);
  const submit = getElement("register-submit", HTMLButtonElement);
  const inputs = [login, email, name, surname, password, confirmation];
  let loginRevision = 0;
  let timer: number | undefined;
  let formRevision = 0;

  function feedback(field: HTMLInputElement, problem: string, note = ""): void {
    const message = getElement(field.id + "-feedback", HTMLParagraphElement);
    field.setCustomValidity(problem);
    field.setAttribute("aria-invalid", String(Boolean(problem)));
    message.classList.toggle("invalid", Boolean(problem));
    message.textContent = problem || note;
  }

  function validate(field: HTMLInputElement): void {
    if (field === login) return; // Availability comes from the server.
    let problem = "";
    let note = "";
    if ((field === name || field === surname) && !validPersonName(field.value)) {
      problem = "Допускаются только буквы латиницы и кириллицы.";
    } else if (field === email && (!validWorkEmail(email.value) || email.validity.typeMismatch)) {
      problem = "Введите рабочую почту в формате name@company.ru.";
    } else if (field === password) {
      problem = passwordProblem(password.value);
      note = "Пароль соответствует требованиям.";
    } else if (field === confirmation && confirmation.value !== password.value) {
      problem = "Пароли не совпадают.";
    }
    feedback(field, problem, note);
  }

  function cancelLoginCheck(): void {
    window.clearTimeout(timer);
    loginRevision++;
  }

  async function checkAvailability(): Promise<void> {
    cancelLoginCheck();
    const current = loginRevision;
    const value = login.value.trim();
    if (!value || submit.disabled) return;
    try {
      await checkLogin(value);
      if (current === loginRevision) feedback(login, "", "Логин свободен.");
    } catch (error) {
      if (current !== loginRevision) return;
      if (error instanceof LoginTakenError) feedback(login, error.message);
      else feedback(login, "", "Не удалось проверить доступность логина.");
    }
  }

  function reset(): void {
    formRevision++;
    cancelLoginCheck();
    form.reset();
    for (const field of inputs) feedback(field, "");
    status.textContent = "";
  }

  login.addEventListener("input", () => {
    cancelLoginCheck();
    feedback(login, login.value.trim() ? "" : "Введите логин.");
    if (login.value.trim()) timer = window.setTimeout(checkAvailability, 350);
  });
  login.addEventListener("blur", checkAvailability);
  for (const field of inputs.filter(input => input !== login)) {
    field.addEventListener("input", () => {
      validate(field);
      if (field === password && confirmation.value) validate(confirmation);
    });
  }

  form.addEventListener("submit", async event => {
    event.preventDefault();
    if (submit.disabled) return;
    if (!login.value.trim()) feedback(login, "Введите логин.");
    for (const field of inputs) validate(field);
    if (!form.reportValidity()) return;
    cancelLoginCheck();
    const current = formRevision;
    const fields = { login: login.value.trim(), email: email.value.trim(), name: name.value.normalize("NFC"),
      surname: surname.value.normalize("NFC"), password: password.value };
    submit.disabled = true;
    for (const field of inputs) field.readOnly = true;
    status.textContent = "Создаём учётную запись…";
    try {
      await register(fields);
      if (current === formRevision && location.hash === "#register") {
        getElement("login-name", HTMLInputElement).value = fields.login;
        reset();
        getElement("login-note", HTMLParagraphElement).textContent = "Учётная запись создана. Введите пароль для входа.";
        location.hash = "login";
      }
    } catch (error) {
      if (current !== formRevision) return;
      status.textContent = "";
      if (error instanceof LoginTakenError) {
        feedback(login, error.message);
        login.focus();
      } else {
        status.textContent = error instanceof Error ? error.message : "Не удалось зарегистрироваться.";
      }
    } finally {
      submit.disabled = false;
      for (const field of inputs) field.readOnly = false;
    }
  });
  return { reset };
}
