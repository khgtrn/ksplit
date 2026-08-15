package i18n

import (
	"strings"
	"testing"

	"ksplit/pkg/preflight"
)

func TestEveryLanguageHasEveryMessage(t *testing.T) {
	for key := range messages[Vietnamese] {
		if messages[English][key] == "" {
			t.Errorf("English translation missing for %q", key)
		}
	}
	for key := range messages[English] {
		if messages[Vietnamese][key] == "" {
			t.Errorf("Vietnamese translation missing for %q", key)
		}
	}
}

func TestTranslatorDefaultsAndToggles(t *testing.T) {
	translator := New("unsupported")
	if translator.Language() != Vietnamese {
		t.Fatalf("default language = %q, want vi", translator.Language())
	}
	translator.Toggle()
	if translator.Language() != English || translator.T(TabSplit) != "Split" {
		t.Fatal("translator did not switch to English")
	}
}

func TestPreflightErrorIsLocalized(t *testing.T) {
	err := &preflight.Error{
		Code:      preflight.CodeInsufficientSpace,
		Path:      "/data",
		Required:  2 * 1024 * 1024 * 1024,
		Available: 1024 * 1024 * 1024,
	}
	translator := New(Vietnamese)
	vietnamese := translator.ErrorMessage(err)
	if !strings.Contains(vietnamese, "Không đủ dung lượng") || !strings.Contains(vietnamese, "2.0 GiB") {
		t.Fatalf("unexpected Vietnamese message: %q", vietnamese)
	}
	translator.SetLanguage(English)
	english := translator.ErrorMessage(err)
	if !strings.Contains(english, "not enough free space") || !strings.Contains(english, "1.0 GiB") {
		t.Fatalf("unexpected English message: %q", english)
	}
}
