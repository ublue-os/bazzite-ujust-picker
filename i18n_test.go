package main

import (
	"reflect"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	zone "github.com/lrstanley/bubblezone"
)

func TestDetectLanguage(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want string
	}{
		{
			name: "empty environment falls back to en",
			env:  map[string]string{},
			want: "en",
		},
		{
			name: "LANG pl_PL.UTF-8 selects pl",
			env:  map[string]string{"LANG": "pl_PL.UTF-8"},
			want: "pl",
		},
		{
			name: "LANG pl selects pl",
			env:  map[string]string{"LANG": "pl"},
			want: "pl",
		},
		{
			name: "LANG pl-PL with modifier selects pl",
			env:  map[string]string{"LANG": "pl-PL@euro"},
			want: "pl",
		},
		{
			name: "LC_MESSAGES overrides LANG",
			env:  map[string]string{"LANG": "en_US.UTF-8", "LC_MESSAGES": "pl_PL.UTF-8"},
			want: "pl",
		},
		{
			name: "LC_ALL=C overrides LC_MESSAGES and LANG to en",
			env:  map[string]string{"LC_ALL": "C", "LC_MESSAGES": "pl_PL.UTF-8", "LANG": "pl_PL.UTF-8"},
			want: "en",
		},
		{
			name: "LC_ALL=POSIX falls back to en",
			env:  map[string]string{"LC_ALL": "POSIX", "LANG": "pl_PL.UTF-8"},
			want: "en",
		},
		{
			name: "unsupported locale falls back to en",
			env:  map[string]string{"LANG": "de_DE.UTF-8"},
			want: "en",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := detectLanguage(func(k string) string {
				return tc.env[k]
			})
			if got != tc.want {
				t.Fatalf("detectLanguage() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestCatalogCompleteness(t *testing.T) {
	for _, lang := range []string{"en", "pl"} {
		cat, ok := catalogs[lang]
		if !ok {
			t.Fatalf("missing catalog for %q", lang)
		}
		v := reflect.ValueOf(cat)
		typ := v.Type()
		for i := range v.NumField() {
			if strings.TrimSpace(v.Field(i).String()) == "" {
				t.Errorf("catalog[%q].%s is empty", lang, typ.Field(i).Name)
			}
		}
		if !strings.Contains(cat.HeaderTitle, "ujust") {
			t.Errorf("catalog[%q].HeaderTitle should keep 'ujust', got %q", lang, cat.HeaderTitle)
		}
		if !strings.Contains(cat.VersionFormat, "ujust-picker") {
			t.Errorf("catalog[%q].VersionFormat should keep 'ujust-picker', got %q", lang, cat.VersionFormat)
		}
	}
}

func TestModelViewsLocalization(t *testing.T) {
	zone.NewGlobal()

	newTestModel := func(msgs i18nMessages) model {
		ti := textinput.New()
		return model{
			categories:     []string{"General", "Gaming"},
			recipesByCat:   map[string][]recipe{"General": {{name: "update", description: "Update system"}}},
			allRecipes:     []recipe{{name: "update", description: "Update system"}},
			currentTab:     0,
			selectedRecipe: 0,
			width:          80,
			actualWidth:    80,
			height:         24,
			ready:          true,
			textInput:      ti,
			msgs:           msgs,
		}
	}

	t.Run("zero-value msgs falls back to English", func(t *testing.T) {
		m := newTestModel(i18nMessages{})
		header := m.headerView()
		if !strings.Contains(header, "Available ujust recipes") {
			t.Errorf("expected English header, got:\n%s", header)
		}
		if !strings.Contains(header, "General") {
			t.Errorf("expected 'General' category, got:\n%s", header)
		}
	})

	t.Run("Polish localization renders UI strings and preserves technical identifiers", func(t *testing.T) {
		m := newTestModel(messagesForLanguage("pl"))
		header := m.headerView()
		for _, want := range []string{"Dostępne przepisy ujust", "Ogólne", "Gaming", "Zmień kategorię"} {
			if !strings.Contains(header, want) {
				t.Errorf("Polish header missing %q:\n%s", want, header)
			}
		}

		footer := m.footerView()
		if !strings.Contains(footer, "Wybrano:") || !strings.Contains(footer, "update") {
			t.Errorf("Polish footer unexpected:\n%s", footer)
		}

		m.ready = false
		if got := m.View(); !strings.Contains(got, "Inicjalizacja...") {
			t.Errorf("expected Polish initializing view, got %q", got)
		}

		m.tooSmall = true
		if got := m.View(); !strings.Contains(got, "Rozmiar terminala jest za mały.") {
			t.Errorf("expected Polish tooSmall view, got %q", got)
		}
	})

	t.Run("search controls localization", func(t *testing.T) {
		m := newTestModel(messagesForLanguage("pl"))
		m.showSearch = true
		m.textInput.Focus()
		header := m.headerView()
		if !strings.Contains(header, "Opuść szukanie") {
			t.Errorf("expected Polish focused search hint, got:\n%s", header)
		}
	})
}

func TestWrapUTF8(t *testing.T) {
	// "żółćzażółć gęśląjaźń" is 20 runes (34 UTF-8 bytes): fits in 20, wraps at 19.
	input := "żółćzażółć gęśląjaźń"
	if got := wrap(input, 20); got != input {
		t.Fatalf("wrap(20) = %q, want %q", got, input)
	}
	if got := wrap(input, 19); got != "żółćzażółć\ngęśląjaźń" {
		t.Fatalf("wrap(19) = %q, want %q", got, "żółćzażółć\ngęśląjaźń")
	}
}
