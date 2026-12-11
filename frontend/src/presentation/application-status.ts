import type { ApplicationStatus } from "../domain/application.js";

export const statusLabels: Record<ApplicationStatus, string> = {
  approved: "Одобрена",
  submitted: "Подана",
  rejected: "Отклонена",
  on_work: "На рассмотрении",
};
