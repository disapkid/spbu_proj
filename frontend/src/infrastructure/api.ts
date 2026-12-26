import { LoginTakenError, type Registration } from "../domain/registration.js";
import { DraftConflictError, type DraftAchievement } from "../application/drafts.js";
import type { AchievementCategory } from "../domain/achievement-category.js";
import type { Application, ApplicationDraft, ApplicationStatus } from "../domain/application.js";
import { evidenceLinks } from "../domain/evidence.js";
import type { FacultyProfile } from "../domain/faculty-profile.js";

export interface Session {
  userId: string;
  token: string;
  expiresAt: string;
}

const sessionKey = "spbu.session";

function parseSession(value: string | null): Session | null {
  try {
    const session = JSON.parse(value ?? "null");
    if (typeof session?.token === "string" && session.token && typeof session.userId === "string" &&
        session.userId && Date.parse(session.expiresAt) > Date.now()) return session;
  } catch {
    // Discard incomplete or obsolete session data.
  }
  return null;
}

export function readSession(): Session | null {
  const shared = localStorage.getItem(sessionKey);
  if (shared !== null) {
    sessionStorage.removeItem(sessionKey);
    const session = parseSession(shared);
    if (!session && shared !== "null") saveSession(null);
    return session;
  }
  const legacy = parseSession(sessionStorage.getItem(sessionKey));
  if (legacy) saveSession(legacy);
  return legacy;
}

export function saveSession(session: Session | null): void {
  // A shared logout takes precedence over legacy sessions left in other tabs.
  localStorage.setItem(sessionKey, JSON.stringify(session));
  sessionStorage.removeItem(sessionKey);
}

export function onSessionChange(callback: () => void): void {
  window.addEventListener("storage", event => {
    if (event.storageArea === localStorage && (event.key === sessionKey || event.key === null)) callback();
  });
}

const json = (method: string, value: unknown): RequestInit => ({
  method, headers: { "Content-Type": "application/json" }, body: JSON.stringify(value),
});

async function request(path: string, options: RequestInit = {}, onUnauthorized?: () => void): Promise<Response> {
  let response: Response;
  try {
    response = await fetch("/api/v1" + path, options);
  } catch {
    throw new Error("Сервер недоступен. Проверьте соединение и повторите попытку.");
  }
  if (!response.ok) {
    if (response.status === 401) onUnauthorized?.();
    const error = await response.json().catch(() => null);
    const message = error?.message || "Не удалось выполнить запрос.";
    if (response.status === 409 && path.startsWith("/auth/")) throw new LoginTakenError(message);
    if (response.status === 409 && path.startsWith("/application-draft")) throw new DraftConflictError(message);
    throw new Error(`${message} (HTTP ${response.status})`);
  }
  return response;
}

function readJson<T>(response: Response): Promise<T> | T {
  return response.status === 204 ? undefined as T : response.json();
}

export const authApi = {
  login: (login: string, password: string) => request("/auth/login", json("POST", { login, password })).then(readJson<Session>),
  checkLogin: (login: string) => request("/auth/check-login?" + new URLSearchParams({ login })).then(readJson<void>),
  register: (fields: Registration) => request("/auth/register", json("POST", fields)).then(readJson<{userId: string}>),
};

function applicationForm(revision: string, title: string, achievements: readonly DraftAchievement[]): FormData {
  const body = new FormData();
  body.set("payload", JSON.stringify({
    revision, title,
    achievements: achievements.map(item => ({
      categoryCode: item.categoryCode,
      description: item.description,
      links: evidenceLinks(item.links),
      documentIds: item.documents.map(doc => doc.id),
      fileCount: item.files.length,
    })),
  }));
  for (const item of achievements) {
    for (const file of item.files) body.append("documents", file);
  }
  return body;
}

export function createPortalApi(session: Session, onUnauthorized: () => void) {
  function authorizedResponse(path: string, options: RequestInit = {}) {
    const headers = new Headers(options.headers);
    headers.set("Authorization", "Bearer " + session.token);
    return request(path, { ...options, headers }, onUnauthorized);
  }
  function authorized<T>(path: string, options: RequestInit = {}) {
    return authorizedResponse(path, options).then(readJson<T>);
  }
  let catalog: Promise<AchievementCategory[]> | undefined;
  const user = new URLSearchParams({ userId: session.userId });
  return {
    profile: () => authorized<FacultyProfile>("/personal-data?" + user),
    list(filter: ApplicationStatus | "") {
      return authorized<Application[]>("/applications?" + new URLSearchParams({ filter }));
    },
    searchCategories(query: string) {
      if (query) return authorized<AchievementCategory[]>("/achievement-categories?" + new URLSearchParams({ q: query }));
      catalog ??= authorized<AchievementCategory[]>("/achievement-categories").catch(error => {
        catalog = undefined;
        throw error;
      });
      return catalog;
    },
    async loadDraft(): Promise<ApplicationDraft | null> {
      const response = await authorizedResponse("/application-draft");
      return response.status === 204 ? null : response.json();
    },
    saveDraft(revision: string, title: string, achievements: readonly DraftAchievement[]) {
      const body = applicationForm(revision, title, achievements);
      return authorized<ApplicationDraft>("/application-draft", { method: "PUT", body });
    },
    deleteDraft(revision: string) {
      return authorized<void>("/application-draft?" + new URLSearchParams({ revision }), { method: "DELETE" });
    },
    submitDraft(revision: string) {
      return authorized<Application>("/application-draft/submit", json("POST", { revision }));
    },
    async downloadAchievementDocument(id: number): Promise<Blob> {
      return (await authorizedResponse(`/achievement-documents/${id}`)).blob();
    },
    updateApplication(id: number, revision: string, title: string, achievements: readonly DraftAchievement[]) {
      const body = applicationForm(revision, title, achievements);
      return authorized<Application>("/applications/" + id, { method: "PUT", body });
    },
    changeStatus(id: number, status: ApplicationStatus, revision: string) {
      return authorized<Application>(`/admin/applications/${id}/status`, json("PATCH", { status, revision }));
    },
    async readAvatar(): Promise<Blob | null> {
      const response = await authorizedResponse("/personal-data/avatar?" + user);
      return response.status === 204 ? null : response.blob();
    },
    uploadAvatar(file: File) {
      const body = new FormData();
      body.set("avatar", file);
      return authorized<void>("/personal-data/avatar?" + user, { method: "PUT", body });
    },
  };
}
