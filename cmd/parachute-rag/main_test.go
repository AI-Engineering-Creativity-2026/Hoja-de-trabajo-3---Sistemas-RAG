package main

import (
	"strings"
	"testing"
)

func TestBuildSystemPromptIncludesContextAndFallback(t *testing.T) {
	context := "Q: ¿Cuándo es el evento?\nA: 29 de septiembre de 2026."
	prompt := buildSystemPrompt(context)

	for _, expected := range []string{
		context,
		fallback,
		"No uses conocimiento externo",
	} {
		if !strings.Contains(prompt, expected) {
			t.Errorf("el prompt debe incluir %q", expected)
		}
	}
}
