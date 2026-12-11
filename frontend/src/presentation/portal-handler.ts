import { getElement } from "./dom.js";

const portalTitle = "Заявочница — Заявки на премирование";

export function mountPortal(signIn: (login: string, password: string) => Promise<void>, resetRegistration: () => void) {
  const portal = getElement("portal", HTMLDivElement);
  const workspace = getElement("application-shell", HTMLDivElement);
  const login = getElement("portal-login", HTMLElement);
  const loginTitle = getElement("login-heading", HTMLHeadingElement);
  const register = getElement("portal-register", HTMLElement);
  const registerTitle = getElement("register-heading", HTMLHeadingElement);
  const loginName = getElement("login-name", HTMLInputElement);
  const submit = getElement("login-submit", HTMLButtonElement);
  const notice = getElement("login-note", HTMLParagraphElement);
  const form = getElement("login-form", HTMLFormElement);
  const password = getElement("login-password", HTMLInputElement);
  const togglePassword = getElement("toggle-password", HTMLButtonElement);
  function setPasswordVisible(visible: boolean): void {
    password.type = visible ? "text" : "password";
    togglePassword.textContent = visible ? "Скрыть" : "Показать";
  }

  function showScreen(screen: string, focus = true): void {
    const registering = screen === "register";
    if (!registering) resetRegistration();
    workspace.hidden = true;
    portal.hidden = false;
    login.hidden = registering;
    register.hidden = !registering;
    const heading = registering ? registerTitle : loginTitle;
    document.title = `Заявочница — ${registering ? "Регистрация" : "Вход"}`;
    if (focus) {
      heading.focus();
    }
  }

  function openWorkspace(): void {
    form.reset();
    setPasswordVisible(false);
    portal.hidden = true;
    workspace.hidden = false;
    document.title = portalTitle;
  }

  window.addEventListener("hashchange", () => {
    if (workspace.hidden) showScreen(window.location.hash.slice(1));
  });
  showScreen(window.location.hash.slice(1), false);
  if (location.hash === "#expired") notice.textContent = "Сессия истекла. Войдите снова.";

  getElement("open-register", HTMLButtonElement).addEventListener("click", () => {
    location.hash = "register";
  });
  togglePassword.addEventListener("click", () => setPasswordVisible(password.type === "password"));
  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (submit.disabled) return;
    submit.disabled = true;
    notice.textContent = "Входим…";
    try {
      await signIn(loginName.value.trim(), password.value);
    } catch (error) {
      notice.textContent = error instanceof Error ? error.message : "Не удалось войти.";
    } finally {
      submit.disabled = false;
    }
  });

  return { openWorkspace };
}
