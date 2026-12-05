import { createApplicationUseCases } from "./application/applications.js";
import { demoProfile } from "./infrastructure/demo-profile.js";
import { createInMemoryApplicationRepository } from "./infrastructure/in-memory-application-repository.js";
import { mountAccount } from "./presentation/account-handler.js";
import { mountApplicationForm } from "./presentation/application-form-handler.js";
import { mountApplications } from "./presentation/applications-handler.js";
import { getElement } from "./presentation/dom.js";
import { layout } from "./presentation/layout.js";
import { mountShell } from "./presentation/shell-handler.js";

const repository = createInMemoryApplicationRepository(demoProfile);
const { list, submit } = createApplicationUseCases(repository);

getElement("app", HTMLDivElement).innerHTML = layout;

const { showView, showToast } = mountShell();
const { showSubmitted } = mountApplications(list);

mountApplicationForm(demoProfile.email, submit, (application) => {
  showView("applications");
  showSubmitted(application);
  showToast("Заявка добавлена в демонстрационный список");
});

mountAccount(demoProfile, () => showToast("В демонстрационном режиме выход недоступен"));
