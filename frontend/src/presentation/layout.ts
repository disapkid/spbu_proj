import { statusLabels } from "./application-status.js";

export const layout = `
<div class="app-shell" id="application-shell" hidden>
  <!-- Sidebar -->
  <aside class="sidebar" aria-label="Основная навигация">
    <div class="sidebar-top">
      <div class="brand-bar">
        <a href="#applications" class="monogram" data-nav="applications">I.N.S</a>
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
        <button class="nav-btn" data-nav="form" type="button">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <path d="M14 3H6a1 1 0 0 0-1 1v16a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1V8z"></path>
            <polyline points="14 3 14 8 19 8"></polyline>
            <line x1="12" y1="12" x2="12" y2="17"></line>
            <line x1="9.5" y1="14.5" x2="14.5" y2="14.5"></line>
          </svg>
          Новая заявка
        </button>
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
      <span class="avatar-dot" data-profile="initials"></span>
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
      <div class="topbar-actions">
        <button class="pill pill-primary pill-sm" id="topbar-cta" type="button">+ Новая заявка</button>
      </div>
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
            <button class="filter-chip" aria-pressed="false" data-filter="Approved" type="button">${statusLabels.Approved}</button>
            <button class="filter-chip" aria-pressed="false" data-filter="Submitted" type="button">${statusLabels.Submitted}</button>
            <button class="filter-chip" aria-pressed="false" data-filter="In Review" type="button">${statusLabels["In Review"]}</button>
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
          <div class="story-timeline" id="story-timeline"></div>
          <div class="story-documents" id="story-documents" hidden>
            <h2>Подтверждающие документы</h2>
            <ul id="story-document-list"></ul>
          </div>
        </div>
      </section>

      <!-- VIEW 2: APPLICATION FORM -->
      <section class="view" id="view-form" aria-labelledby="heading-form">
        <div class="view-header">
          <div>
            <div class="eyebrow">Форма подачи</div>
            <h1 class="view-heading" id="heading-form" tabindex="-1">Новая заявка</h1>
          </div>
        </div>

        <form class="form-card" id="application-form" novalidate>
          <div class="form-bar">
            <span class="form-bar-title">Заявка на премирование</span>
            <button class="pill pill-primary pill-sm" id="submit-application" type="submit">Подать заявку</button>
          </div>
          <div class="form-body">
            <div class="field">
              <label for="app-title">Название заявки</label>
              <input id="app-title" name="title" type="text" placeholder="Например, грант на оснащение мастерской" required>
            </div>

            <div class="field">
              <label for="app-summary">Краткое описание</label>
              <textarea id="app-summary" name="summary" placeholder="Опишите проект, сроки и необходимые ресурсы." required></textarea>
            </div>

            <fieldset class="attachment-field" id="attachment-field">
              <legend>Подтверждающие документы</legend>
              <div class="drop-zone" id="document-drop-zone">
                <p id="document-drop-hint">Перетащите файлы сюда</p>
                <button class="pill pill-outline pill-sm" id="choose-documents" type="button" aria-describedby="document-drop-hint">
                  Выбрать файлы
                </button>
                <input id="application-documents" name="documents" type="file" multiple hidden>
              </div>
              <ul class="attachment-list" id="attachment-list" aria-live="polite"></ul>
            </fieldset>
            <p class="form-error" id="application-error" role="alert" hidden></p>
          </div>
        </form>
      </section>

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
                src="https://tryjuice.ai/api/photos/c4d7e15c-5880-4c03-9eed-78baf47d4c4d/0.jpg"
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
              <div class="privacy-row">
                <div class="privacy-left">
                  <div class="shield-tile" aria-hidden="true">
                    <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
                      <path d="M12 3l7 3v6c0 4.5-3 7.5-7 9-4-1.5-7-4.5-7-9V6l7-3z"></path>
                      <polyline points="9 12 11 14 15 10"></polyline>
                    </svg>
                  </div>
                  <div>
                    <div class="info-card-title">Демонстрационный кабинет</div>
                    <div class="privacy-description">В кабинете показан пример профиля преподавателя.</div>
                  </div>
                </div>
                <span class="tag tag-approved">Демо</span>
              </div>
            </div>
          </div>
        </div>
      </section>
    </main>
  </div>
</div>

<div class="toast" id="toast" role="status" aria-live="polite"></div>
`;
