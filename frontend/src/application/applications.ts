import type { Application, ApplicationStatus } from "../domain/application.js";

export interface ApplicationRepository {
  list(filter: ApplicationStatus | ""): Promise<readonly Application[]>;
}

export function createApplicationUseCases(repository: ApplicationRepository) {
  return {
    list: (filter: ApplicationStatus | "") => repository.list(filter),
  };
}
