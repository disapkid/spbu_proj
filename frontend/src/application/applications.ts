import type { Application, ApplicationDraft } from "../domain/application.js";

export interface ApplicationRepository {
  list(): Promise<readonly Application[]>;
  create(draft: ApplicationDraft): Promise<Application>;
}

export function createApplicationUseCases(repository: ApplicationRepository) {
  return {
    list: () => repository.list(),
    submit: (draft: ApplicationDraft) => repository.create({
      title: draft.title.trim(),
      email: draft.email.trim(),
      summary: draft.summary.trim(),
    }),
  };
}
