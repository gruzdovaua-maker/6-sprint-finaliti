package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// Convert автоматически определяет, что пришло на вход, обычный текст или код Морзе и возвращает результат конвертации
// Если на вход пришла пустая строка(или строка из одних пробелов),возвращается ошибка
func Convert(input string) (string, error) {
	// Убираем пробельные символы (пробелы, табы, переводы строк)с обоих концов. Файлы часто заканчиваются переводом строки,
	//    и это не должно ломать определение типа
	trimmed := strings.TrimSpace(input)

	// Пустой вход конвертировать нечего. Возвращаем ошибку, которую хендлер потом превратит в 500-й статус
	if trimmed == "" {
		return "", errors.New("empty input")
	}

	// Определяем тип
	//    strings.ContainsFunc проверяет, есть ли в строке хоть один символ, для которого функция-предикат вернёт true
	hasNonMorse := strings.ContainsFunc(trimmed, func(r rune) bool {
		return r != '.' && r != '-' && r != ' ' && r != '\n' && r != '\r' && r != '\t'
	})

	// Конвертирую в нужную сторону и возвращаю результат
	if hasNonMorse {
		// В строке есть буквы/цифры- это текст. Переводим в Морзе
		return morse.ToMorse(trimmed), nil
	}

	// Тут в строке только точки, тире и пробелы- это Морзе. Переводим в текст
	return morse.ToText(trimmed), nil
}
