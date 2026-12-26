import type { Application, ApplicationStatus } from "../domain/application.js";

export interface ApplicationCreate {
  title: string;
  summary: string;
  documents: readonly File[];
}

export interface ApplicationRepository {
  list(filter: ApplicationStatus | ""): Promise<readonly Application[]>;
  create(draft: ApplicationCreate): Promise<Application>;
}

export function createApplicationUseCases(repository: ApplicationRepository) {
  return {
    list: (filter: ApplicationStatus | "") => repository.list(filter),
    submit: (draft: ApplicationCreate) => repository.create({
      title: draft.title.trim(),
      summary: draft.summary.trim(),
      documents: draft.documents,
    }),
  };
}
