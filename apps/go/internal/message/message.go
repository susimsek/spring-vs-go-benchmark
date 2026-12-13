// Package message loads embedded translations and resolves request languages.
package message

import (
	"embed"
	"encoding/json"

	fiberi18n "github.com/gofiber/contrib/v3/i18n"
	"github.com/gofiber/fiber/v3"
	"golang.org/x/text/language"
)

//go:embed i18n/*.json
var files embed.FS

var english = loadEnglish()
var supportedLanguages = []language.Tag{language.English, language.Turkish}
var matcher = language.NewMatcher(supportedLanguages)
var translator = fiberi18n.New(&fiberi18n.Config{
	RootPath: "i18n", FormatBundleFile: "json", UnmarshalFunc: json.Unmarshal,
	AcceptLanguages: supportedLanguages,
	Loader:          fiberi18n.LoaderFunc(files.ReadFile),
	LangHandler: func(ctx fiber.Ctx, _ string) string {
		tags, _, err := language.ParseAcceptLanguage(ctx.Get(fiber.HeaderAcceptLanguage))
		if err != nil {
			return language.English.String()
		}
		_, index, _ := matcher.Match(tags...)
		return supportedLanguages[index].String()
	},
})

func loadEnglish() map[string]string {
	data, err := files.ReadFile("i18n/en.json")
	if err != nil {
		panic(err)
	}
	var messages map[string]string
	if err := json.Unmarshal(data, &messages); err != nil {
		panic(err)
	}
	return messages
}

// Text returns an English message by key.
func Text(key string) string {
	if text, ok := english[key]; ok {
		return text
	}
	return key
}

// Localize resolves the request language, falling back to English.
func Localize(ctx fiber.Ctx, key string) string {
	if _, ok := english[key]; !ok {
		return key
	}
	ctx.Vary(fiber.HeaderAcceptLanguage)
	value, err := translator.Localize(ctx, key)
	if err != nil {
		return Text(key)
	}
	return value
}
