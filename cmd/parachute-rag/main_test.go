package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/openai/openai-go/v3"
)

func TestBuildSystemPromptIncludesContextAndFallback(t *testing.T) {
	context := "Q: ¿Cuándo es el evento?\nA: 29 de septiembre de 2026."
	prompt := buildSystemPrompt(context)

	for _, expected := range []string{
		context,
		fallback,
		"No uses conocimiento externo",
		"máximo seis viñetas breves",
		"consulta tiene varias partes",
	} {
		if !strings.Contains(prompt, expected) {
			t.Errorf("el prompt debe incluir %q", expected)
		}
	}
}

func TestSocialAnswer(t *testing.T) {
	tests := []struct {
		intent       string
		hasPrevious  bool
		wantResponse string
		wantHandled  bool
	}{
		{"GREETING", false, "¡Hola! ¿Qué deseas saber sobre el evento de Parachute S.A.?", true},
		{"GREETING", true, "¿Qué deseas consultar sobre el evento?", true},
		{"SOCIAL", true, "Estoy aquí para ayudarte con preguntas sobre el evento de Parachute S.A.", true},
		{"DECLINE", true, "De acuerdo. Cuando tengas una pregunta sobre el evento, estaré aquí para ayudarte.", true},
		{"OUT_OF_SCOPE", false, "", false},
		{"FAQ", false, "", false},
	}

	for _, tt := range tests {
		response, handled := socialAnswer(tt.intent, tt.hasPrevious)
		if response != tt.wantResponse || handled != tt.wantHandled {
			t.Errorf("socialAnswer(%q, %t) = (%q, %t)", tt.intent, tt.hasPrevious, response, handled)
		}
	}
}

func TestKeepRecentConversation(t *testing.T) {
	messages := []openai.ChatCompletionMessageParamUnion{
		openai.UserMessage("1"), openai.AssistantMessage("2"),
		openai.UserMessage("3"), openai.AssistantMessage("4"),
	}

	recent := keepRecentConversation(messages, 2)
	if len(recent) != 2 {
		t.Fatalf("len(recent) = %d; se esperaba 2", len(recent))
	}
	if len(keepRecentConversation(messages, 4)) != 4 {
		t.Error("no se deben eliminar mensajes cuando no se supera el límite")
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
