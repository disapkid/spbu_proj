import { passwordRequirements } from "../domain/registration.js";

export const portalLayout = `
<div class="portal-shell" id="portal">
  <header class="topbar portal-topbar">
    <div class="portal-brand">
      <a href="#login" class="monogram">Заявочница</a>
      <span>Портал преподавателя</span>
    </div>
  </header>

  <main class="portal-stage">
    <p id="session-loading" role="status" hidden>Загружаем личный кабинет…</p>
    <section class="portal-auth" id="portal-login" aria-labelledby="login-heading">
      <h1 class="view-heading portal-heading" id="login-heading" tabindex="-1">Вход в «Заявочницу»</h1>
      <form class="form-card" id="login-form" aria-describedby="login-note">
        <div class="form-bar">
          <span class="form-bar-title">Личный кабинет</span>
        </div>
        <div class="form-body">
          <p class="portal-note" id="login-note" role="status"></p>
          <div class="field">
            <label for="login-name">Логин</label>
            <input id="login-name" name="login" type="text" autocomplete="username" required>
          </div>
          <div class="field">
            <div class="portal-field-head">
              <label for="login-password">Пароль</label>
            </div>
            <div class="portal-password">
              <input id="login-password" name="password" type="password" autocomplete="current-password" required>
              <button class="portal-text-button" id="toggle-password" type="button"
                aria-controls="login-password">Показать</button>
            </div>
          </div>
          <button class="pill pill-primary" id="login-submit" type="submit">Войти</button>
          <button class="pill pill-outline" id="open-register" type="button">Зарегистрироваться</button>
        </div>
      </form>
    </section>

    <section class="portal-auth" id="portal-register" aria-labelledby="register-heading" hidden>
      <h1 class="view-heading portal-heading" id="register-heading" tabindex="-1">Регистрация</h1>
      <form class="form-card" id="register-form">
        <div class="form-bar">
          <span class="form-bar-title">Учётная запись</span>
        </div>
        <div class="form-body">
          <div class="field">
            <label for="register-login">Логин</label>
            <input id="register-login" type="text" autocomplete="username" required aria-describedby="register-login-feedback">
            <p id="register-login-feedback" class="field-feedback" aria-live="polite"></p>
          </div>
          <div class="field">
            <label for="register-name">Имя</label>
            <input id="register-name" type="text" autocomplete="given-name" required aria-describedby="register-name-feedback">
            <p id="register-name-feedback" class="field-feedback" aria-live="polite"></p>
          </div>
          <div class="field">
            <label for="register-surname">Фамилия</label>
            <input id="register-surname" type="text" autocomplete="family-name" required aria-describedby="register-surname-feedback">
            <p id="register-surname-feedback" class="field-feedback" aria-live="polite"></p>
          </div>
          <div class="field">
            <label for="register-email">Рабочая почта</label>
            <input id="register-email" type="email" placeholder="name@example.org" autocomplete="email" required aria-describedby="register-email-feedback">
            <p id="register-email-feedback" class="field-feedback" aria-live="polite"></p>
          </div>
          <div class="field">
            <label for="register-password">Пароль</label>
            <input id="register-password" type="password" minlength="8" autocomplete="new-password" required aria-describedby="register-password-hint register-password-feedback">
            <p class="portal-note" id="register-password-hint">${passwordRequirements}</p>
            <p id="register-password-feedback" class="field-feedback" aria-live="polite"></p>
          </div>
          <div class="field">
            <label for="register-password-confirmation">Повторите пароль</label>
            <input id="register-password-confirmation" type="password" autocomplete="new-password" required aria-describedby="register-password-confirmation-feedback">
            <p id="register-password-confirmation-feedback" class="field-feedback" aria-live="polite"></p>
          </div>
          <div class="portal-registration-actions">
            <button class="pill pill-primary" id="register-submit" type="submit">Зарегистрироваться</button>
            <p class="portal-note" id="register-status" role="status"></p>
          </div>
          <a class="portal-text-button portal-sso" href="#login">Уже есть учётная запись? Войти</a>
        </div>
      </form>
    </section>

  </main>

  <footer class="portal-footer">Заявочница — Заявки на премирование</footer>
</div>
`;
