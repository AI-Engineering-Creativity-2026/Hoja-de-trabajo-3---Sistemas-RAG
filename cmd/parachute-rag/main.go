package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

const (
	faqFile  = "FAQs_Parachute_SA_Guatemala_2026.txt"
	fallback = "No puedo responder esa pregunta con la información disponible en las preguntas frecuentes."
)

func main() {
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

		answer, err := ask(context.Background(), client, model, systemPrompt, question)
		if err != nil {
			fmt.Fprintf(os.Stderr, "No fue posible obtener una respuesta del proveedor: %v\n", err)
			continue
		}
		fmt.Printf("Agente: %s\n", answer)
	}
}

func buildSystemPrompt(faq string) string {
	return fmt.Sprintf(`Eres el agente de preguntas frecuentes de Parachute S.A.
Responde solamente con datos explícitos del CONTEXTO.
No uses conocimiento externo, no supongas ni inventes información.
Si la respuesta no aparece en el CONTEXTO, responde exactamente:
"%s"
Responde en español, de manera clara y concisa.

CONTEXTO:
%s`, fallback, faq)
}

func ask(ctx context.Context, client openai.Client, model, systemPrompt, question string) (string, error) {
	completion, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model: model,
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
