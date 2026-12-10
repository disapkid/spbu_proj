export const portalLayout = `
<div class="portal-shell" id="portal">
  <header class="topbar portal-topbar">
    <div class="portal-brand">
      <a href="#login" class="monogram">I.N.S</a>
      <span>Портал преподавателя</span>
    </div>
  </header>

  <main class="portal-stage">
    <section class="portal-auth" id="portal-login" aria-labelledby="login-heading">
      <h1 class="view-heading portal-heading" id="login-heading" tabindex="-1">Вход в I.N.S</h1>
      <form class="form-card" id="login-form" aria-describedby="login-note">
        <div class="form-bar">
          <span class="form-bar-title">Личный кабинет</span>
          <span class="tag tag-submitted">Демо</span>
        </div>
        <div class="form-body">
          <p class="portal-note" id="login-note">Используйте тестовые данные или откройте демо без входа.</p>
          <div class="field">
            <label for="login-email">Рабочая почта</label>
            <input id="login-email" type="email" placeholder="name@example.org" autocomplete="off" required>
          </div>
          <div class="field">
            <div class="portal-field-head">
              <label for="login-password">Пароль</label>
              <button class="portal-text-button" id="forgot-password" type="button">Забыли пароль?</button>
            </div>
            <div class="portal-password">
              <input id="login-password" type="password" autocomplete="off" required>
              <button class="portal-text-button" id="toggle-password" type="button"
                aria-controls="login-password">Показать</button>
            </div>
          </div>
          <button class="pill pill-primary" type="submit">Войти в демо</button>
          <button class="pill pill-outline" id="open-demo" type="button">Открыть демо без входа</button>
          <button class="portal-text-button portal-sso" id="university-sso" type="button">Войти через университет (SSO)</button>
        </div>
      </form>
      <div class="portal-login-footer">
        <a class="portal-text-button" href="#register">Зарегистрироваться</a>
        <button class="portal-text-button" id="request-access" type="button">Запросить доступ</button>
      </div>
    </section>

    <section class="portal-auth" id="portal-register" aria-labelledby="register-heading" hidden>
      <h1 class="view-heading portal-heading" id="register-heading" tabindex="-1">Регистрация</h1>
      <form class="form-card" id="register-form" aria-describedby="register-note">
        <div class="form-bar">
          <span class="form-bar-title">Учётная запись</span>
        </div>
        <div class="form-body">
          <p class="portal-note" id="register-note">Предпросмотр формы. Используйте тестовые данные.</p>
          <div class="field">
            <label for="register-name">Имя</label>
            <input id="register-name" type="text" autocomplete="given-name" required>
          </div>
          <div class="field">
            <label for="register-surname">Фамилия</label>
            <input id="register-surname" type="text" autocomplete="family-name" required>
          </div>
          <div class="field">
            <label for="register-email">Рабочая почта</label>
            <input id="register-email" type="email" placeholder="name@example.org" autocomplete="email" required>
          </div>
          <div class="field">
            <label for="register-password">Пароль</label>
            <input id="register-password" type="password" autocomplete="new-password" required>
          </div>
          <div class="field">
            <label for="register-password-confirmation">Повторите пароль</label>
            <input id="register-password-confirmation" type="password" autocomplete="new-password" required>
          </div>
          <div class="portal-registration-actions">
            <button class="pill pill-primary" type="submit">Зарегистрироваться</button>
            <p class="portal-note" id="register-status" role="status"></p>
          </div>
          <a class="portal-text-button portal-sso" href="#login">Уже есть учётная запись? Войти</a>
        </div>
      </form>
    </section>

    <section class="form-card portal-error" id="portal-error" aria-labelledby="portal-error-title" hidden>
      <div class="form-bar">
        <span class="form-bar-title">Пример ответа HTTP</span>
        <span class="tag" id="portal-error-tag"></span>
      </div>
      <div class="form-body">
        <div class="portal-error-banner" aria-hidden="true">
          <span class="portal-code" id="portal-error-code"></span>
          <span class="shield-tile" id="portal-error-icon"></span>
        </div>
        <h1 class="view-heading" id="portal-error-title" tabindex="-1"></h1>
        <p class="portal-note" id="portal-error-description"></p>
        <div class="portal-error-actions">
          <a class="pill pill-primary" href="#login">Перейти ко входу</a>
          <button class="pill pill-outline" id="error-open-demo" type="button">Открыть демо-заявки</button>
        </div>
      </div>
    </section>
  </main>

  <footer class="portal-footer">I.N.S — Заявки на премирование</footer>
</div>
`;
