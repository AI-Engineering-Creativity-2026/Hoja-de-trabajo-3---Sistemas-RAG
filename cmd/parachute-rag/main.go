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
	intentTokenLimit    = 64
)

const intentPrompt = `Clasifica la intención del ÚLTIMO mensaje de la persona usando el significado y el contexto reciente de la conversación. Responde exactamente con UNA de estas etiquetas, sin explicación:
GREETING: saludo, aun con otro idioma o errores de escritura.
SOCIAL: charla breve, agradecimiento o respuesta social que no pide información.
DECLINE: la persona indica que no necesita ayuda o no desea continuar.
FAQ: pregunta sustantiva sobre la información del evento o el contenido de las FAQs. Si mezcla una pregunta respondible de las FAQs con una opinión o dato no disponible, clasifícala como FAQ.
OUT_OF_SCOPE: petición sustantiva sin respuesta en las FAQs, opinión o información personal.
No clasifiques por coincidencia de palabras: interpreta el significado.`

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
	conversation := make([]openai.ChatCompletionMessageParamUnion, 0, 12)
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

		conversation = append(conversation, openai.UserMessage(question))
		intent, err := classifyIntent(context.Background(), client, model, conversation)
		if err != nil {
			// If intent detection is incomplete, the RAG answer is the safe fallback:
			// it still refuses information outside the FAQ context.
			intent = "FAQ"
		}
		if answer, handled := socialAnswer(intent, len(conversation) > 1); handled {
			conversation = append(conversation, openai.AssistantMessage(answer))
			conversation = keepRecentConversation(conversation, 12)
			fmt.Printf("Agente: %s\n", answer)
			continue
		}

		answer, err := ask(context.Background(), client, model, systemPrompt, conversation)
		if err != nil {
			fmt.Fprintf(os.Stderr, "No fue posible obtener una respuesta del proveedor: %v\n", err)
			conversation = conversation[:len(conversation)-1]
			continue
		}
		conversation = append(conversation, openai.AssistantMessage(answer))
		conversation = keepRecentConversation(conversation, 12)
		fmt.Printf("Agente: %s\n", answer)
	}
}

func classifyIntent(ctx context.Context, client openai.Client, model string, conversation []openai.ChatCompletionMessageParamUnion) (string, error) {
	messages := []openai.ChatCompletionMessageParamUnion{openai.SystemMessage(intentPrompt)}
	messages = append(messages, keepRecentConversation(conversation, 6)...)

	completion, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model:               model,
		MaxCompletionTokens: openai.Int(intentTokenLimit),
		ReasoningEffort:     shared.ReasoningEffortLow,
		Messages:            messages,
	})
	if err != nil {
		return "", err
	}
	if len(completion.Choices) == 0 {
		return "", errors.New("el proveedor no devolvió una clasificación")
	}

	fields := strings.Fields(strings.ToUpper(strings.TrimSpace(completion.Choices[0].Message.Content)))
	if len(fields) == 0 {
		return "", errors.New("el proveedor devolvió una clasificación vacía")
	}
	label := fields[0]
	switch label {
	case "GREETING", "SOCIAL", "DECLINE", "FAQ", "OUT_OF_SCOPE":
		return label, nil
	default:
		return "", fmt.Errorf("clasificación no válida: %q", label)
	}
}

func socialAnswer(intent string, hasPreviousResponse bool) (string, bool) {
	switch intent {
	case "GREETING":
		if hasPreviousResponse {
			return "¿Qué deseas consultar sobre el evento?", true
		}
		return "¡Hola! ¿Qué deseas saber sobre el evento de Parachute S.A.?", true
	case "SOCIAL":
		return "Estoy aquí para ayudarte con preguntas sobre el evento de Parachute S.A.", true
	case "DECLINE":
		return "De acuerdo. Cuando tengas una pregunta sobre el evento, estaré aquí para ayudarte.", true
	default:
		return "", false
	}
}

func keepRecentConversation(conversation []openai.ChatCompletionMessageParamUnion, maxMessages int) []openai.ChatCompletionMessageParamUnion {
	if len(conversation) <= maxMessages {
		return conversation
	}
	return conversation[len(conversation)-maxMessages:]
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
Si una consulta no aparece de forma explícita en el CONTEXTO, o pide una opinión
o información personal, responde exactamente:
"%s"
Si una consulta tiene varias partes, responde las partes respaldadas por el
CONTEXTO y, para cada parte no respaldada, usa el mensaje de rechazo anterior.
Responde en español, de manera clara y concisa.
Si preguntan qué información contiene el texto, resume todas sus secciones en
máximo seis viñetas breves; no enumeres cada detalle ni uses tablas.

CONTEXTO:
%s`, fallback, faq)
}

func ask(ctx context.Context, client openai.Client, model, systemPrompt string, conversation []openai.ChatCompletionMessageParamUnion) (string, error) {
	messages := make([]openai.ChatCompletionMessageParamUnion, 0, len(conversation)+1)
	messages = append(messages, openai.SystemMessage(systemPrompt))
	messages = append(messages, conversation...)

	completion, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model:               model,
		MaxCompletionTokens: openai.Int(maxCompletionTokens),
		ReasoningEffort:     shared.ReasoningEffortLow,
		Messages:            messages,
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
