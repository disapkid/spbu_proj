import { getElement } from "./dom.js";
import { errorScreens } from "./portal-errors.js";
import { mountRegistration } from "./registration-handler.js";

const portalTitle = "I.N.S — Заявки на премирование";

export function mountPortal(onOpenApplications: () => void, showToast: (message: string) => void) {
  const portal = getElement("portal", HTMLDivElement);
  const workspace = getElement("application-shell", HTMLDivElement);
  const login = getElement("portal-login", HTMLElement);
  const loginTitle = getElement("login-heading", HTMLHeadingElement);
  const register = getElement("portal-register", HTMLElement);
  const registerTitle = getElement("register-heading", HTMLHeadingElement);
  const registration = mountRegistration();
  const form = getElement("login-form", HTMLFormElement);
  const password = getElement("login-password", HTMLInputElement);
  const togglePassword = getElement("toggle-password", HTMLButtonElement);
  const error = getElement("portal-error", HTMLElement);
  const errorTitle = getElement("portal-error-title", HTMLHeadingElement);
  const errorCode = getElement("portal-error-code", HTMLSpanElement);
  const errorTag = getElement("portal-error-tag", HTMLSpanElement);
  const errorIcon = getElement("portal-error-icon", HTMLSpanElement);
  const errorDescription = getElement("portal-error-description", HTMLParagraphElement);

  function setPasswordVisible(visible: boolean): void {
    password.type = visible ? "text" : "password";
    togglePassword.textContent = visible ? "Скрыть" : "Показать";
  }

  function showScreen(screen: string, focus = true): void {
    const details = errorScreens.find(({ code }) => screen === `error-${code}`);
    const registering = screen === "register";
    if (!registering) {
      registration.reset();
    }

    if (details) {
      errorCode.textContent = details.code;
      errorTag.textContent = details.label;
      errorTag.className = `tag ${details.tone}`;
      errorTitle.textContent = details.title;
      errorDescription.textContent = details.description;
      errorIcon.innerHTML = `<svg width="20" height="20" viewBox="0 0 24 24" fill="none"
        stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">${details.icon}</svg>`;
    }

    workspace.hidden = true;
    portal.hidden = false;
    login.hidden = registering || Boolean(details);
    register.hidden = !registering;
    error.hidden = !details;
    const heading = details ? errorTitle : registering ? registerTitle : loginTitle;
    document.title = `I.N.S — ${details ? `Ошибка ${details.code}` : registering ? "Регистрация" : "Вход"}`;
    if (focus) {
      heading.focus();
    }
  }

  function openDemo(): void {
    form.reset();
    setPasswordVisible(false);
    portal.hidden = true;
    workspace.hidden = false;
    document.title = portalTitle;
    onOpenApplications();
  }

  window.addEventListener("hashchange", () => showScreen(window.location.hash.slice(1)));
  showScreen(window.location.hash.slice(1), false);

  togglePassword.addEventListener("click", () => setPasswordVisible(password.type === "password"));
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    openDemo();
  });
  getElement("open-demo", HTMLButtonElement).addEventListener("click", openDemo);
  getElement("error-open-demo", HTMLButtonElement).addEventListener("click", openDemo);

  const demoMessages = {
    "forgot-password": "Восстановление пароля недоступно в демо.",
    "university-sso": "Вход через университет недоступен в демо.",
    "request-access": "Запрос доступа недоступен в демо.",
  };
  for (const [id, message] of Object.entries(demoMessages)) {
    getElement(id, HTMLButtonElement).addEventListener("click", () => showToast(message));
  }

  return {
    showLogin(): void {
      window.history.replaceState(null, "", "#login");
      showScreen("login");
    },
  };
}
