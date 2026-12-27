package web

import (
	"context"
	"net/http"
	"strconv"
	"strings"
)

// Supported languages; Russian is the default (as the former AcceptHeaderLocaleResolver).
const (
	LangRU = "ru"
	LangKK = "kk"
	LangEN = "en"
)

type langKey struct{}

// Language middleware picks the best supported language from Accept-Language.
func Language(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lang := pickLanguage(r.Header.Get("Accept-Language"))
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), langKey{}, lang)))
	})
}

func LangFrom(ctx context.Context) string {
	if l, ok := ctx.Value(langKey{}).(string); ok {
		return l
	}
	return LangRU
}

func pickLanguage(header string) string {
	best, bestQ := LangRU, -1.0
	for _, part := range strings.Split(header, ",") {
		tag, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		base, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(tag)), "-")
		if base != LangRU && base != LangKK && base != LangEN {
			continue
		}
		q := 1.0
		if v, ok := strings.CutPrefix(strings.TrimSpace(params), "q="); ok {
			if parsed, err := strconv.ParseFloat(v, 64); err == nil {
				q = parsed
			}
		}
		if q > bestQ {
			best, bestQ = base, q
		}
	}
	return best
}

// messages are the former messages_{ru,kk,en}.properties; "{max}" is substituted by Msg.
var messages = map[string]map[string]string{
	LangRU: {
		"validation.error.general":                "Ошибка валидации входных данных",
		"validation.event.title.required":         "Название мероприятия обязательно",
		"validation.event.title.size":             "Название не должно превышать {max} символов",
		"validation.event.description.required":   "Описание мероприятия обязательно",
		"validation.event.start_at.required":      "Дата начала обязательна",
		"validation.event.end_at.required":        "Дата окончания обязательна",
		"validation.event.city_id.required":       "Город обязателен",
		"validation.event.format.required":        "Формат мероприятия обязателен",
		"validation.event.price.positive_or_zero": "Цена не может быть отрицательной",
		"validation.event.location.size":          "Локация не должна превышать {max} символов",
		"validation.event.currency.size":          "Некорректный код валюты",
		"validation.event.source_url.size":        "Ссылка на источник не должна превышать {max} символов",
		"validation.event.image_url.size":         "Ссылка на постер не должна превышать {max} символов",
		"validation.event.image_url.invalid":      "Ссылка на постер должна начинаться с https://",
		"validation.performer.name.required":      "Укажите имя участника",
		"validation.performer.name.size":          "Имя участника не должно превышать {max} символов",
		"validation.performer.role.size":          "Роль участника не должна превышать {max} символов",
		"validation.performer.description.size":   "Описание участника не должно превышать {max} символов",
		"validation.performer.image_url.size":     "Ссылка на фото не должна превышать {max} символов",
		"validation.event.performers.size":        "Не больше {max} участников",
	},
	LangKK: {
		"validation.error.general":                "Енгізілген деректерді тексеру қатесі",
		"validation.event.title.required":         "Іс-шараның атауы міндетті",
		"validation.event.title.size":             "Атауы {max} таңбадан аспауы керек",
		"validation.event.description.required":   "Іс-шараның сипаттамасы міндетті",
		"validation.event.start_at.required":      "Басталу уақыты міндетті",
		"validation.event.end_at.required":        "Аяқталу уақыты міндетті",
		"validation.event.city_id.required":       "Қала таңдалуы міндетті",
		"validation.event.format.required":        "Іс-шара форматы міндетті",
		"validation.event.price.positive_or_zero": "Бағасы теріс сан болмауы керек",
		"validation.event.location.size":          "Мекенжай {max} таңбадан аспауы керек",
		"validation.event.currency.size":          "Валюта коды дұрыс емес",
		"validation.event.source_url.size":        "Дереккөз сілтемесі {max} таңбадан аспауы керек",
		"validation.event.image_url.size":         "Постер сілтемесі {max} таңбадан аспауы керек",
		"validation.event.image_url.invalid":      "Постер сілтемесі https:// деп басталуы керек",
		"validation.performer.name.required":      "Қатысушының атын көрсетіңіз",
		"validation.performer.name.size":          "Қатысушының аты {max} таңбадан аспауы керек",
		"validation.performer.role.size":          "Қатысушының рөлі {max} таңбадан аспауы керек",
		"validation.performer.description.size":   "Қатысушының сипаттамасы {max} таңбадан аспауы керек",
		"validation.performer.image_url.size":     "Фото сілтемесі {max} таңбадан аспауы керек",
		"validation.event.performers.size":        "{max} қатысушыдан артық емес",
	},
	LangEN: {
		"validation.error.general":                "Input validation error",
		"validation.event.title.required":         "Event title is required",
		"validation.event.title.size":             "Title must not exceed {max} characters",
		"validation.event.description.required":   "Event description is required",
		"validation.event.start_at.required":      "Start date is required",
		"validation.event.end_at.required":        "End date is required",
		"validation.event.city_id.required":       "City is required",
		"validation.event.format.required":        "Event format is required",
		"validation.event.price.positive_or_zero": "Price must not be negative",
		"validation.event.location.size":          "Location must not exceed {max} characters",
		"validation.event.currency.size":          "Invalid currency code",
		"validation.event.source_url.size":        "Source URL must not exceed {max} characters",
		"validation.event.image_url.size":         "Poster URL must not exceed {max} characters",
		"validation.event.image_url.invalid":      "Poster URL must start with https://",
		"validation.performer.name.required":      "Performer name is required",
		"validation.performer.name.size":          "Performer name must not exceed {max} characters",
		"validation.performer.role.size":          "Performer role must not exceed {max} characters",
		"validation.performer.description.size":   "Performer description must not exceed {max} characters",
		"validation.performer.image_url.size":     "Photo URL must not exceed {max} characters",
		"validation.event.performers.size":        "No more than {max} performers",
	},
}

// Msg resolves a message key for lang, falling back to Russian. Strings that are not keys
// (the fixed Russian messages of the auth and organization forms) are returned unchanged.
func Msg(lang, key string, max int) string {
	text, ok := messages[lang][key]
	if !ok {
		if text, ok = messages[LangRU][key]; !ok {
			text = key
		}
	}
	return strings.ReplaceAll(text, "{max}", strconv.Itoa(max))
}
