package main

import (
	"os"
	"path/filepath"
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
		"máximo seis viñetas breves",
		"conversación general",
	} {
		if !strings.Contains(prompt, expected) {
			t.Errorf("el prompt debe incluir %q", expected)
		}
	}
}

func TestSocialResponse(t *testing.T) {
	tests := []struct {
		question       string
		greetingShown  bool
		wantResponse   string
		wantHandled    bool
		wantGreetedNow bool
	}{
		{"Hola", false, "¡Hola! ¿Qué deseas saber sobre el evento de Parachute S.A.?", true, true},
		{"holis", false, "¡Hola! ¿Qué deseas saber sobre el evento de Parachute S.A.?", true, true},
		{"holap", false, "¡Hola! ¿Qué deseas saber sobre el evento de Parachute S.A.?", true, true},
		{"hloa", false, "¡Hola! ¿Qué deseas saber sobre el evento de Parachute S.A.?", true, true},
		{"hola", true, "¿Qué deseas consultar sobre el evento?", true, true},
		{"no", false, "De acuerdo. Cuando tengas una pregunta sobre el evento, estaré aquí para ayudarte.", true, false},
		{"¿Cómo estás?", false, "Estoy aquí para responder preguntas sobre el evento de Parachute S.A. ¿Qué deseas saber?", true, false},
		{"hlois", false, "", false, false},
	}

	for _, tt := range tests {
		response, handled, greeted := socialResponse(tt.question, tt.greetingShown)
		if response != tt.wantResponse || handled != tt.wantHandled || greeted != tt.wantGreetedNow {
			t.Errorf("socialResponse(%q, %t) = (%q, %t, %t)", tt.question, tt.greetingShown, response, handled, greeted)
		}
	}
}

func TestIsLikelyHola(t *testing.T) {
	for _, greeting := range []string{"hola", "holis", "holap", "hloa", "holaaa"} {
		if !isLikelyHola(greeting) {
			t.Errorf("isLikelyHola(%q) = false; se esperaba true", greeting)
		}
	}
	for _, notGreeting := range []string{"hola como estas", "como estas", "nada"} {
		if isLikelyHola(notGreeting) {
			t.Errorf("isLikelyHola(%q) = true; se esperaba false", notGreeting)
		}
	}
}

func TestLoadDotEnvLoadsValuesAndKeepsExistingEnvironment(t *testing.T) {
	tempFile := filepath.Join(t.TempDir(), ".env")
	contents := "# configuración local\nDOTENV_TEST_NEW='nuevo valor'\nDOTENV_TEST_EXISTING=file\n"
	if err := os.WriteFile(tempFile, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("DOTENV_TEST_EXISTING", "terminal")
	defer os.Unsetenv("DOTENV_TEST_NEW")
	if err := loadDotEnv(tempFile); err != nil {
		t.Fatalf("loadDotEnv devolvió un error: %v", err)
	}

	if got := os.Getenv("DOTENV_TEST_NEW"); got != "nuevo valor" {
		t.Errorf("DOTENV_TEST_NEW = %q; se esperaba %q", got, "nuevo valor")
	}
	if got := os.Getenv("DOTENV_TEST_EXISTING"); got != "terminal" {
		t.Errorf("DOTENV_TEST_EXISTING = %q; se esperaba %q", got, "terminal")
	}
}

func TestFAQResponseTokenLimitIsBrief(t *testing.T) {
	if maxCompletionTokens != 512 {
		t.Errorf("maxCompletionTokens = %d; se esperaba 512", maxCompletionTokens)
	}
}
