package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/shared"
)

const (
	faqFile  = "FAQs_Parachute_SA_Guatemala_2026.txt"
	fallback = "No puedo responder esa pregunta porque no está cubierta por las preguntas frecuentes del evento de Parachute S.A."

	// FAQ answers should be brief. This cap prevents reasoning-capable models from
	// spending unnecessary time producing a long response.
	maxCompletionTokens = 512
)

func main() {
	if err := loadDotEnv(".env"); err != nil {
		fmt.Fprintf(os.Stderr, "No se pudo cargar .env: %v\n", err)
		os.Exit(1)
	}

	faq, err := os.ReadFile(faqFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "No se pudo leer %s: %v\n", faqFile, err)
		os.Exit(1)
	}

	apiKey := strings.TrimSpace(os.Getenv("LLM_API_KEY"))
	baseURL := strings.TrimSpace(os.Getenv("LLM_BASE_URL"))
	model := strings.TrimSpace(os.Getenv("LLM_MODEL"))
	if apiKey == "" || baseURL == "" || model == "" {
		fmt.Fprintln(os.Stderr, "Faltan LLM_API_KEY, LLM_BASE_URL o LLM_MODEL. Copia .env.example y configura tus variables de entorno.")
		os.Exit(1)
	}

	client := openai.NewClient(
		option.WithAPIKey(apiKey),
		option.WithBaseURL(strings.TrimRight(baseURL, "/")),
	)
	systemPrompt := buildSystemPrompt(string(faq))

	fmt.Println("Agente FAQ de Parachute S.A.")
	fmt.Println("Escribe una pregunta o Bye para salir.")

	scanner := bufio.NewScanner(os.Stdin)
	greetingShown := false
	for {
		fmt.Print("\nTú: ")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Fprintf(os.Stderr, "Error al leer la entrada: %v\n", err)
			}
			fmt.Println("\nHasta luego.")
			return
		}

		question := strings.TrimSpace(scanner.Text())
		if strings.EqualFold(question, "bye") {
			fmt.Println("Hasta luego.")
			return
		}
		if question == "" {
			fmt.Println("Agente: Escribe una pregunta sobre el evento.")
			continue
		}
		if response, handled, greeted := socialResponse(question, greetingShown); handled {
			greetingShown = greeted
			fmt.Printf("Agente: %s\n", response)
			continue
		}

		answer, err := ask(context.Background(), client, model, systemPrompt, question)
		if err != nil {
			fmt.Fprintf(os.Stderr, "No fue posible obtener una respuesta del proveedor: %v\n", err)
			continue
		}
		fmt.Printf("Agente: %s\n", answer)
	}
}

// socialResponse handles a few clear conversational turns without calling the
// model. This prevents vague input from being misclassified as a greeting.
func socialResponse(question string, greetingShown bool) (string, bool, bool) {
	normalized := strings.ToLower(strings.TrimSpace(question))
	normalized = strings.NewReplacer(
		"¿", "", "?", "", "¡", "", "!", "", ".", "", ",", "",
		"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u",
	).Replace(normalized)
	normalized = strings.Join(strings.Fields(normalized), " ")

	switch normalized {
	case "buenas", "buenos dias", "buenas tardes", "buenas noches":
		if greetingShown {
			return "¿Qué deseas consultar sobre el evento?", true, true
		}
		return "¡Hola! ¿Qué deseas saber sobre el evento de Parachute S.A.?", true, true
	case "no", "no gracias", "nada":
		return "De acuerdo. Cuando tengas una pregunta sobre el evento, estaré aquí para ayudarte.", true, greetingShown
	case "como estas", "como estas tu":
		return "Estoy aquí para responder preguntas sobre el evento de Parachute S.A. ¿Qué deseas saber?", true, greetingShown
	case "bien y tu", "bien y usted":
		return "Me alegra. Puedes preguntarme cualquier detalle disponible sobre el evento.", true, greetingShown
	default:
		if isLikelyHola(normalized) {
			if greetingShown {
				return "¿Qué deseas consultar sobre el evento?", true, true
			}
			return "¡Hola! ¿Qué deseas saber sobre el evento de Parachute S.A.?", true, true
		}
		return "", false, greetingShown
	}
}

// isLikelyHola accepts short informal variants and a single swapped character
// of "hola", while avoiding longer sentences that may include an actual FAQ.
func isLikelyHola(text string) bool {
	if len([]rune(text)) < 3 || len([]rune(text)) > 7 {
		return false
	}
	if strings.HasPrefix(text, "hol") {
		return true
	}
	return damerauLevenshteinDistance(text, "hola") <= 1
}

func damerauLevenshteinDistance(left, right string) int {
	a := []rune(left)
	b := []rune(right)
	distance := make([][]int, len(a)+1)
	for i := range distance {
		distance[i] = make([]int, len(b)+1)
		distance[i][0] = i
	}
	for j := range distance[0] {
		distance[0][j] = j
	}

	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			cost := 0
			if a[i-1] != b[j-1] {
				cost = 1
			}
			distance[i][j] = min(
				distance[i-1][j]+1,
				distance[i][j-1]+1,
				distance[i-1][j-1]+cost,
			)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				distance[i][j] = min(distance[i][j], distance[i-2][j-2]+1)
			}
		}
	}
	return distance[len(a)][len(b)]
}

// loadDotEnv loads simple KEY=VALUE entries from a local .env file. Existing
// environment variables take precedence so deployments can provide their own
// configuration without changing the file.
func loadDotEnv(path string) error {
	contents, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}

	for lineNumber, line := range strings.Split(string(contents), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		key, value, found := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if !found || key == "" {
			return fmt.Errorf("línea %d: se esperaba KEY=VALUE", lineNumber+1)
		}
		if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
			if value[0] == '"' {
				unquoted, err := strconv.Unquote(value)
				if err != nil {
					return fmt.Errorf("línea %d: valor entre comillas inválido: %w", lineNumber+1, err)
				}
				value = unquoted
			} else {
				value = value[1 : len(value)-1]
			}
		}
		if _, alreadySet := os.LookupEnv(key); alreadySet {
			continue
		}
		if err := os.Setenv(key, value); err != nil {
			return fmt.Errorf("línea %d: %w", lineNumber+1, err)
		}
	}
	return nil
}

func buildSystemPrompt(faq string) string {
	return fmt.Sprintf(`Eres el agente de preguntas frecuentes de Parachute S.A.
Responde solamente con datos explícitos del CONTEXTO.
No uses conocimiento externo, no supongas ni inventes información.
Si la respuesta no aparece de forma explícita en el CONTEXTO, o la consulta pide
una opinión, conversación general o información personal, responde exactamente:
"%s"
Responde en español, de manera clara y concisa.
Si preguntan qué información contiene el texto, resume todas sus secciones en
máximo seis viñetas breves; no enumeres cada detalle ni uses tablas.

CONTEXTO:
%s`, fallback, faq)
}

func ask(ctx context.Context, client openai.Client, model, systemPrompt, question string) (string, error) {
	completion, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model:               model,
		MaxCompletionTokens: openai.Int(maxCompletionTokens),
		ReasoningEffort:     shared.ReasoningEffortLow,
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(systemPrompt),
			openai.UserMessage(question),
		},
	})
	if err != nil {
		return "", err
	}
	if len(completion.Choices) == 0 {
		return "", errors.New("el proveedor no devolvió opciones de respuesta")
	}

	answer := strings.TrimSpace(completion.Choices[0].Message.Content)
	if answer == "" {
		return "", errors.New("el proveedor devolvió una respuesta vacía")
	}
	return answer, nil
}
