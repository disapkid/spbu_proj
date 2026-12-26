import { createApplicationUseCases } from "./application/applications.js";
import { createDraftEditor } from "./application/drafts.js";
import { authApi, createPortalApi, onSessionChange, readSession, saveSession, type Session } from "./infrastructure/api.js";
import { legacyDraft } from "./infrastructure/local-draft.js";
import { mountAccount } from "./presentation/account-handler.js";
import { mountApplicationForm } from "./presentation/application-form-handler.js";
import { mountApplications } from "./presentation/applications-handler.js";
import { getElement } from "./presentation/dom.js";
import { workspaceLayout } from "./presentation/layout.js";
import { mountPortal } from "./presentation/portal-handler.js";
import { portalLayout } from "./presentation/portal-layout.js";
import { mountRegistration } from "./presentation/registration-handler.js";
import { mountShell } from "./presentation/shell-handler.js";

getElement("app", HTMLDivElement).innerHTML = portalLayout + '<div class="app-shell" id="application-shell" hidden></div>';

function signOut(hash = "#login"): void {
  saveSession(null);
  history.replaceState(null, "", hash);
  location.reload();
}

const registration = mountRegistration(authApi.checkLogin, authApi.register);
const portal = mountPortal(async (login, password) => {
  const session = await authApi.login(login, password);
  saveSession(session);
  await openAccount(session);
}, registration.reset);

async function openAccount(session: Session): Promise<void> {
  const api = createPortalApi(session, () => {
    const active = readSession();
    if (!active || active.token === session.token) signOut("#expired");
  });
  const profile = await api.profile();
  if (readSession()?.token !== session.token) return;
  const { list } = createApplicationUseCases(api);
  const isAdmin = profile.role === "admin";
  getElement("application-shell", HTMLDivElement).innerHTML = workspaceLayout(isAdmin);
  const shell = mountShell();
  const refresh = mountApplications(list, isAdmin, api, shell.showToast);
  if (!isAdmin) {
    const editor = createDraftEditor(api, legacyDraft(session.userId));
    mountApplicationForm(editor, shell.showToast, () => {
      shell.showView("applications");
      refresh();
    });
  }
  mountAccount(profile, () => signOut(), api.readAvatar, api.uploadAvatar);
  history.replaceState(null, "", "#applications");
  portal.openWorkspace();
  shell.showView("applications", false);
}

onSessionChange(() => location.reload());

const session = readSession();
if (session && location.hash !== "#register") {
  const login = getElement("portal-login", HTMLElement);
  const loading = getElement("session-loading", HTMLParagraphElement);
  login.hidden = true;
  loading.hidden = false;
  document.title = "Заявочница — Личный кабинет";
  openAccount(session).catch(error => {
    login.hidden = false;
    document.title = "Заявочница — Вход";
    getElement("login-note", HTMLParagraphElement).textContent =
      error instanceof Error ? error.message : "Не удалось загрузить профиль.";
  }).finally(() => { loading.hidden = true; });
}
