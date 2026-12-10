import type { ApplicationRepository } from "../application/applications.js";
import type { Application } from "../domain/application.js";
import type { FacultyProfile } from "../domain/faculty-profile.js";
import { demoApplications } from "./demo-applications.js";

export function createInMemoryApplicationRepository(
  profile: Pick<FacultyProfile, "name" | "department">,
): ApplicationRepository {
  const applications = [...demoApplications];
  let nextId = Math.max(0, ...applications.map((application) => application.id)) + 1;

  return {
    async list() {
      return [...applications];
    },
    async create(draft) {
      const today = new Date().toLocaleDateString("ru-RU", {
        month: "short",
        day: "numeric",
        year: "numeric",
      });
      const application: Application = {
        id: nextId++,
        title: draft.title,
        department: profile.department,
        status: "Submitted",
        date: today,
        summary: draft.summary,
        documents: [...draft.documents],
        story: [
          { date: today, label: "Заявка подана", note: `Автор заявки — ${profile.name}`, done: true },
          { date: "Ожидается", label: "Рассмотрение комиссией", note: "Заявка в очереди на рассмотрение", done: false },
          { date: "Ожидается", label: "Итоговое решение", note: "Ожидается подтверждение", done: false },
        ],
      };
      applications.unshift(application);
      return application;
    },
  };
}
