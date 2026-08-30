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
		"consulta es únicamente un saludo",
	} {
		if !strings.Contains(prompt, expected) {
			t.Errorf("el prompt debe incluir %q", expected)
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
