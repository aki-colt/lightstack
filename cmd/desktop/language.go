package main

import (
	"github.com/aki-colt/lightstack/internal/extensions/settings"
	"github.com/aki-colt/lightstack/internal/locale"
)

func tr(key string) string { return locale.Text(key) }

func (x *screen) languages() {
	line(func() {
		note(tr("language.label"))
		for _, tag := range locale.Languages() {
			label := locale.Name(tag)
			if tag == locale.Current() {
				note("✓ " + label)
				continue
			}
			tool(label, func() {
				if x.busy {
					return
				}
				if err := settings.SaveLanguage(tag); err != nil {
					x.notice.Set(tr("language.error"))
					return
				}
				locale.Select(tag)
				syncDocumentLanguage(tag)
				x.notice.Set("")
				x.language.Set(tag)
			})
		}
	})
}

func initLanguage() {
	locale.Select(settings.Language())
	syncDocumentLanguage(locale.Current())
}
