import { attachmentField } from "./attachment-field.js";
import { statusLabels } from "./application-status.js";

export function workspaceLayout(isAdmin: boolean): string {
  return `
  <!-- Sidebar -->
  <aside class="sidebar" aria-label="Основная навигация">
    <div class="sidebar-top">
      <div class="brand-bar">
        <a href="#applications" class="monogram" data-nav="applications">Заявочница</a>
      </div>
      <nav class="nav-group" aria-label="Разделы">
        <button class="nav-btn active" aria-current="page" data-nav="applications" type="button">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <rect x="3" y="4" width="18" height="16" rx="1"></rect>
            <line x1="3" y1="10" x2="21" y2="10"></line>
            <line x1="9" y1="10" x2="9" y2="20"></line>
          </svg>
          Заявки
        </button>
${isAdmin ? "" : `
        <button class="nav-btn" data-nav="form" type="button">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <path d="M14 3H6a1 1 0 0 0-1 1v16a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1V8z"></path>
            <polyline points="14 3 14 8 19 8"></polyline>
            <line x1="12" y1="12" x2="12" y2="17"></line>
            <line x1="9.5" y1="14.5" x2="14.5" y2="14.5"></line>
          </svg>
          Новая заявка
        </button>`}
        <button class="nav-btn" data-nav="account" type="button">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <circle cx="12" cy="8" r="4"></circle>
            <path d="M5 20a7 7 0 0 1 14 0"></path>
          </svg>
          Личный кабинет
        </button>
      </nav>
    </div>

    <button class="sidebar-footer" data-nav="account" type="button" aria-label="Открыть личный кабинет">
      <span class="avatar-dot">
        <span data-profile="initials"></span>
        <img id="sidebar-portrait" alt="" hidden>
      </span>
      <span class="user-meta">
        <span class="user-name" data-profile="name"></span>
        <span class="user-dept" data-profile="department"></span>
      </span>
    </button>
  </aside>

  <!-- Main Workspace -->
  <div class="main">
    <header class="topbar">
      <div class="topbar-title" id="topbar-title">Заявки</div>
${isAdmin ? "" : `
      <div class="topbar-actions">
        <button class="pill pill-primary pill-sm" id="topbar-cta" type="button">+ Новая заявка</button>
      </div>`}
    </header>

    <main class="workspace">
      <!-- VIEW 1: APPLICATIONS STORY -->
      <section class="view active" id="view-applications" aria-labelledby="heading-applications">
        <div class="view-header">
          <div>
            <div class="eyebrow">История заявок</div>
            <h1 class="view-heading" id="heading-applications" tabindex="-1">Заявки на премирование</h1>
          </div>
          <div class="filter-strip" role="group" aria-label="Фильтр по статусу">
            <button class="filter-chip active" aria-pressed="true" data-filter="all" type="button">Все</button>
            <button class="filter-chip" aria-pressed="false" data-filter="approved" type="button">${statusLabels.approved}</button>
            <button class="filter-chip" aria-pressed="false" data-filter="submitted" type="button">${statusLabels.submitted}</button>
            <button class="filter-chip" aria-pressed="false" data-filter="on_work" type="button">${statusLabels.on_work}</button>
            <button class="filter-chip" aria-pressed="false" data-filter="rejected" type="button">${statusLabels.rejected}</button>
          </div>
        </div>

        <div class="table-card">
          <table class="app-table">
            <thead>
              <tr>
                <th scope="col">Заявка</th>
                <th scope="col">Кафедра</th>
                <th scope="col">Статус</th>
                <th scope="col">Дата подачи</th>
              </tr>
            </thead>
            <tbody id="applications-tbody"></tbody>
          </table>
        </div>

        <!-- Application Story Detail -->
        <div class="story-panel" id="story-panel" aria-live="polite">
          <div class="story-top">
            <div>
              <div class="story-title" id="story-title"></div>
              <div class="story-sub" id="story-sub"></div>
            </div>
            <button class="close-btn" id="close-story" type="button" aria-label="Закрыть историю заявки">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
                <line x1="18" y1="6" x2="6" y2="18"></line>
                <line x1="6" y1="6" x2="18" y2="18"></line>
              </svg>
            </button>
          </div>
          <form id="review-application" hidden>
            <label for="next-status">Новый статус</label>
            <select id="next-status"></select>
            <button class="pill pill-outline pill-sm" type="submit">Изменить статус</button>
          </form>
          <p id="story-feedback" role="status"></p>
          <div class="story-timeline" id="story-timeline"></div>
          <form id="edit-application" class="field" hidden>
            <label for="edit-title">Название заявки</label><input id="edit-title" required>
            <label for="edit-summary">Краткое описание</label><textarea id="edit-summary" required></textarea>
            <button class="pill pill-outline pill-sm" type="submit">Сохранить изменения</button>
          </form>
          <button class="pill pill-outline pill-sm" id="start-edit" type="button" hidden>Редактировать</button>
          <div class="story-documents" id="story-documents" hidden>
            <h2>Подтверждающие документы</h2>
            <ul id="story-document-list"></ul>
          </div>
        </div>
      </section>

${isAdmin ? "" : `
      <!-- VIEW 2: APPLICATION FORM -->
      <section class="view" id="view-form" aria-labelledby="heading-form">
        <div class="view-header">
          <div>
            <div class="eyebrow">Заявки на премирование</div>
            <h1 class="view-heading" id="heading-form" tabindex="-1">Новая заявка</h1>
          </div>
        </div>

        <form class="form-card" id="application-form">
          <div class="form-bar">
            <h2 class="form-bar-title">Достижения <span id="achievement-count"></span></h2>
            <span class="tag tag-draft">Черновик</span>
          </div>
          <div class="form-body">
            <p class="draft-note">Черновик хранится только в этом браузере. Отправка пока недоступна.</p>
            <div id="achievements"></div>
            <button type="button" id="add-achievement" class="pill pill-secondary" aria-haspopup="dialog">
              <span aria-hidden="true">+</span> Добавить достижение
            </button>
            <p class="form-error" id="application-error" role="alert" hidden></p>
          </div>
          <div class="draft-actions">
            <button type="submit" id="save-draft" class="pill pill-primary">Сохранить черновик</button>
            <span id="draft-status" role="status"></span>
            <button type="button" id="discard-draft" class="draft-link" hidden>Удалить черновик</button>
          </div>
        </form>

        <dialog id="category-dialog" aria-labelledby="category-heading">
          <div class="form-bar">
            <h2 class="form-bar-title" id="category-heading">Выберите категорию достижения</h2>
            <button class="close-btn" type="button" data-dismiss aria-label="Закрыть выбор категории">×</button>
          </div>
          <div class="field category-search">
            <label for="category-query">Поиск категории</label>
            <input type="search" id="category-query" placeholder="Код или ключевые слова" autocomplete="off"
              aria-controls="category-results" autofocus>
            <span id="category-feedback" role="status"></span>
          </div>
          <div id="category-results"></div>
        </dialog>

        <dialog id="remove-achievement-dialog" aria-labelledby="remove-heading" aria-describedby="remove-message">
          <div class="form-bar">
            <h2 class="form-bar-title" id="remove-heading">Удалить достижение?</h2>
            <button class="close-btn" type="button" data-dismiss aria-label="Закрыть окно подтверждения">×</button>
          </div>
          <div class="form-body">
            <p id="remove-message"></p>
            <div class="remove-actions">
              <button type="button" class="pill pill-secondary" data-dismiss autofocus>Отмена</button>
              <button type="button" class="pill pill-danger" id="confirm-remove">Удалить</button>
            </div>
          </div>
        </dialog>
      </section>`}

      <!-- VIEW 3: PRIVATE ACCOUNT -->
      <section class="view" id="view-account" aria-labelledby="heading-account">
        <div class="view-header">
          <div>
            <div class="eyebrow">Личный кабинет</div>
            <h1 class="view-heading" id="heading-account" tabindex="-1" data-profile="name"></h1>
          </div>
          <button class="pill pill-outline pill-sm" id="signout-btn" type="button">Выйти</button>
        </div>

        <div class="account-grid">
          <div class="portrait-card">
            <div class="portrait-frame">
              <span class="portrait-initials" aria-hidden="true" data-profile="initials"></span>
              <img
                id="faculty-portrait"
                alt="Портрет преподавателя"
                hidden
              >
            </div>
            <div class="portrait-caption">
              <div class="portrait-name" data-profile="name"></div>
              <div class="portrait-role" data-profile="role"></div>
            </div>
          </div>

          <div class="account-cards">
            <div class="info-card">
              <div class="info-card-head">
                <h2 class="info-card-title">Профиль преподавателя</h2>
              </div>
              <div class="kv-list">
                <div>
                  <div class="kv-label">Электронная почта</div>
                  <div class="kv-val" data-profile="email"></div>
                </div>
                <div>
                  <div class="kv-label">Номер сотрудника</div>
                  <div class="kv-val" data-profile="id"></div>
                </div>
                <div>
                  <div class="kv-label">Кафедра</div>
                  <div class="kv-val" data-profile="department"></div>
                </div>
                <div>
                  <div class="kv-label">Семестр</div>
                  <div class="kv-val" data-profile="term"></div>
                </div>
              </div>
            </div>

            <div class="info-card">
              <form id="avatar-form" class="field">
                ${attachmentField("avatar", "Аватар · PNG или JPEG, до 40 МБ", ".png,.jpg,.jpeg")}
                <button class="pill pill-outline pill-sm" type="submit">Сохранить аватар</button>
                <p id="avatar-feedback" role="status"></p>
              </form>
            </div>
          </div>
        </div>
      </section>
    </main>
  </div>

<div class="toast" id="toast" role="status" aria-live="polite"></div>
`;
}
