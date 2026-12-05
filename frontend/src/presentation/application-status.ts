import type { ApplicationStatus } from "../domain/application.js";

export const statusLabels: Record<ApplicationStatus, string> = {
  Approved: "Одобрена",
  Submitted: "Подана",
  "In Review": "На рассмотрении",
};
