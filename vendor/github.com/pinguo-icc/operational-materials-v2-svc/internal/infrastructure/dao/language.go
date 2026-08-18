package dao

import (
	"golang.org/x/text/language"
)

const DefaultLocal = "defaultLocal"

var Languages = []string{
	DefaultLocal,
	language.SimplifiedChinese.String(),
	language.TraditionalChinese.String(),
	language.English.String(),
	language.Japanese.String(),
	language.Thai.String(),
	language.Vietnamese.String(),
	language.Indonesian.String(),
	language.Korean.String(),
	language.Hindi.String(),
	language.Spanish.String(),
}
