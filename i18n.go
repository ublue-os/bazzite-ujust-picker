package main

import (
	"os"
	"strings"
)

type i18nMessages struct {
	VersionFormat       string
	ErrorRunningProgram string
	RunningRecipeFormat string
	HeaderTitle         string
	TopControl          string
	TopControlSearch    string
	BottomControl       string
	BottomControlSearch string
	SelectedPrefix      string
	TerminalTooSmall    string
	Initializing        string
	DefaultCategory     string
}

var catalogs = map[string]i18nMessages{
	"en": {
		VersionFormat:       "ujust-picker version %s, commit %s, built at %s\n",
		ErrorRunningProgram: "Error running program:",
		RunningRecipeFormat: "Running recipe: %s...\n\n",
		HeaderTitle:         "Available ujust recipes",
		TopControl:          "← → Change Category | ↑ ↓ Navigate Recipes",
		TopControlSearch:    "↑ ↓ Navigate Recipes",
		BottomControl:       "s: Toggle Search | c: Toggle Code | Enter: Select | Esc: Exit",
		BottomControlSearch: "s: Toggle Search | c: Toggle Code | Enter: Select | Esc: Unfocus Search",
		SelectedPrefix:      "Selected: ",
		TerminalTooSmall:    "Your terminal size is too small.\nPlease resize the terminal window.",
		Initializing:        "\n  Initializing...",
		DefaultCategory:     "General",
	},
	"pl": {
		VersionFormat:       "ujust-picker wersja %s, commit %s, zbudowano %s\n",
		ErrorRunningProgram: "Błąd uruchamiania programu:",
		RunningRecipeFormat: "Uruchamianie przepisu: %s...\n\n",
		HeaderTitle:         "Dostępne przepisy ujust",
		TopControl:          "← → Zmień kategorię | ↑ ↓ Przeglądaj przepisy",
		TopControlSearch:    "↑ ↓ Przeglądaj przepisy",
		BottomControl:       "s: Wyszukaj | c: Pokaż kod | Enter: Wybierz | Esc: Wyjdź",
		BottomControlSearch: "s: Wyszukaj | c: Pokaż kod | Enter: Wybierz | Esc: Opuść szukanie",
		SelectedPrefix:      "Wybrano: ",
		TerminalTooSmall:    "Rozmiar terminala jest za mały.\nProszę powiększyć okno terminala.",
		Initializing:        "\n  Inicjalizacja...",
		DefaultCategory:     "Ogólne",
	},
}

// detectLanguage resolves the UI language from LC_ALL, LC_MESSAGES, and LANG.
// It returns "pl" for Polish locales and falls back to "en" otherwise.
func detectLanguage(getenv func(string) string) string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		val := strings.TrimSpace(getenv(key))
		if val == "" {
			continue
		}
		return normalizeLocale(val)
	}
	return "en"
}

func normalizeLocale(locale string) string {
	// Strip encoding (e.g. ".UTF-8") and modifier (e.g. "@euro").
	if idx := strings.IndexAny(locale, ".@"); idx != -1 {
		locale = locale[:idx]
	}
	locale = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(locale), "_", "-"))
	if locale == "" || locale == "c" || locale == "posix" {
		return "en"
	}
	lang := locale
	if idx := strings.Index(locale, "-"); idx != -1 {
		lang = locale[:idx]
	}
	if _, ok := catalogs[lang]; ok {
		return lang
	}
	return "en"
}

func messagesForLanguage(lang string) i18nMessages {
	if m, ok := catalogs[lang]; ok {
		return m
	}
	return catalogs["en"]
}

func currentMessages() i18nMessages {
	return messagesForLanguage(detectLanguage(os.Getenv))
}
