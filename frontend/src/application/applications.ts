import type { Application } from "../domain/application.js";

export interface ApplicationDraft {
  title: string;
  summary: string;
  documents: readonly File[];
}

export interface ApplicationRepository {
  list(): Promise<readonly Application[]>;
  create(draft: ApplicationDraft): Promise<Application>;
}

export function createApplicationUseCases(repository: ApplicationRepository) {
  return {
    list: () => repository.list(),
    submit: (draft: ApplicationDraft) => repository.create({
      title: draft.title.trim(),
      summary: draft.summary.trim(),
      documents: draft.documents,
    }),
  };
}
