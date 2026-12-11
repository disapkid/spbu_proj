package errors

import "errors"

const profileNotFoundMessage = "Профиль пользователя не найден"

var (
	ErrAvatarTooLarge          = errors.New("Размер аватара не должен превышать 40 МБ")
	ErrLoginTaken              = errors.New("Такой логин уже занят")
	ErrForbidden               = errors.New("Нет доступа к данным указанного пользователя")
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
	ErrInvalidRequest       InvalidData = "Некорректные данные запроса"
	ErrInvalidStatus        InvalidData = "Некорректный статус заявки"
	ErrNoChanges            InvalidData = "Укажите хотя бы одно поле заявки"
	ErrEmptyTitle           InvalidData = "Укажите название заявки"
	ErrEmptySummary         InvalidData = "Укажите описание заявки"
	ErrMissingProfile       InvalidData = profileNotFoundMessage
	ErrInvalidAvatar        InvalidData = "Загрузите изображение PNG или JPEG с расширением .png, .jpg или .jpeg"
	ErrEmptyDocumentName    InvalidData = "Укажите имя документа"
	ErrInvalidDocumentSize  InvalidData = "Размер каждого документа должен быть больше 0 и не превышать 10 МиБ"
	ErrInvalidDocumentsSize InvalidData = "Общий размер документов не должен превышать 25 МиБ"
	ErrInvalidDocumentType  InvalidData = "Допустимые форматы документов: PDF, PNG и JPEG"
)
