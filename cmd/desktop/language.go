package main

import (
	"github.com/aki-colt/lightstack/internal/extensions/settings"
	"github.com/aki-colt/lightstack/internal/locale"
)

func tr(key string) string { return locale.Text(key) }

func (x *screen) languages() {
	x.preferenceChoice(tr("language.label"), locale.Current(), locale.Languages(), locale.Name, func(tag string, restore func()) {
		if err := settings.SaveLanguage(tag); err != nil {
			restore()
			x.notice.Set(tr("language.error"))
			return
		}
		locale.Select(tag)
		syncDocumentLanguage(tag)
		x.notice.Set("")
		x.language.Set(tag)
	})
}

func initLanguage() {
	locale.Select(settings.Language())
	syncDocumentLanguage(locale.Current())
}
