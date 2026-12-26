package errors

import "errors"

const profileNotFoundMessage = "Профиль пользователя не найден"

var (
	ErrDocumentNotFound        = errors.New("Вложение заявки не найдено")
	ErrAvatarTooLarge          = errors.New("Размер аватара не должен превышать 40 МБ")
	ErrLoginTaken              = errors.New("Такой логин уже занят")
	ErrForbidden               = errors.New("Нет доступа к данным указанного пользователя")
	ErrAdminCannotSubmit       = errors.New("Администратор не может подать заявку")
	ErrAdminForbidden          = errors.New("Недостаточно прав для выполнения операции")
	ErrProfileNotFound         = errors.New(profileNotFoundMessage)
	ErrApplicationNotFound     = errors.New("Заявка не найдена")
	ErrInvalidStatusTransition = errors.New("Статус заявки можно менять только вперёд")
	ErrInternal                = errors.New("Внутренняя ошибка сервера")
	ErrUnauthorized            = errors.New("Токен отсутствует или недействителен")
	ErrInvalidCredentials      = errors.New("Неверный логин или пароль")
	ErrMissingFilter           = errors.New("Укажите параметр filter")
)

type InvalidData string

func (e InvalidData) Error() string { return string(e) }

const (
	ErrInvalidParams        InvalidData = "Некорректные параметры запроса"
	ErrInvalidPassword      InvalidData = "Минимальная длина пароля — 8 символов. Пароль должен содержать заглавную и строчную буквы, цифру и спецсимвол"
	ErrInvalidRequest       InvalidData = "Некорректные данные запроса"
	ErrInvalidStatus        InvalidData = "Некорректный статус заявки"
	ErrNoChanges            InvalidData = "Укажите хотя бы одно поле заявки"
	ErrEmptyTitle           InvalidData = "Укажите название заявки"
	ErrEmptySummary         InvalidData = "Укажите описание заявки"
	ErrNoAchievements       InvalidData = "Добавьте хотя бы одно достижение"
	ErrUnknownCategory      InvalidData = "Выберите категорию достижения из справочника"
	ErrMissingDescription   InvalidData = "Укажите описание достижения"
	ErrMissingEvidence      InvalidData = "Добавьте ссылку или подтверждающий документ к достижению"
	ErrMissingProfile       InvalidData = profileNotFoundMessage
	ErrInvalidAvatar        InvalidData = "Загрузите изображение PNG или JPEG с расширением .png, .jpg или .jpeg"
	ErrEmptyDocumentName    InvalidData = "Укажите имя документа"
	ErrInvalidDocumentSize  InvalidData = "Размер каждого документа должен быть больше 0 и не превышать 10 МиБ"
	ErrInvalidDocumentsSize InvalidData = "Общий размер документов не должен превышать 25 МиБ"
	ErrInvalidDocumentType  InvalidData = "Допустимые форматы документов: PDF, PNG и JPEG"
)
