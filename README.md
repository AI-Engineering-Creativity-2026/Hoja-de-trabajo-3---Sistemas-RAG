# Agente FAQ RAG — Parachute S.A.

Demo de terminal para responder preguntas del evento de paracaidismo de Parachute
S.A. Usa una arquitectura RAG mínima: el programa lee
`FAQs_Parachute_SA_Guatemala_2026.txt` al iniciar y lo entrega como contexto al
modelo en cada pregunta.

El agente está escrito en Go y usa el SDK oficial `openai-go`, por lo que puede
usar un proveedor compatible con la API de OpenAI, como Groq o NVIDIA Build.

## Requisitos

- Go 1.26 o superior.
- Una API key de un proveedor OpenAI-compatible.

## Configuración

No subas una API key al repositorio. Copia el archivo de ejemplo y coloca tus
datos localmente:

```bash
cp .env.example .env
```

Exporta las variables en tu terminal (o cárgalas con la herramienta que
prefieras):

```bash
export LLM_API_KEY="tu-api-key"
export LLM_BASE_URL="https://api.groq.com/openai/v1"
export LLM_MODEL="llama-3.3-70b-versatile"
```

Para NVIDIA Build, utiliza la URL base y un modelo disponibles en tu cuenta.

## Ejecutar

```bash
go mod download
go run ./cmd/parachute-rag
```

Ejemplo de sesión:

```text
Tú: ¿Cuánto pesa el límite para saltar?
Agente: El límite máximo es de 100 kg (220 lbs).

Tú: ¿Cuál es la capital de Francia?
Agente: No puedo responder esa pregunta con la información disponible en las preguntas frecuentes.

Tú: Bye
Hasta luego.
```

Es posible hacer múltiples preguntas por sesión. Escribe `Bye` o usa `Ctrl-C`
para salir.

## Verificación

```bash
go test ./...
go vet ./...
```

Antes de entregar, graba un video corto sin narración mostrando el arranque, una
pregunta respondible, una pregunta fuera del archivo, varias preguntas y la
salida del programa.
