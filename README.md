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

Edita `.env` con las credenciales y el modelo de tu proveedor. Por ejemplo, para
NVIDIA Build:

```bash
LLM_API_KEY="tu-api-key"
LLM_BASE_URL="https://integrate.api.nvidia.com/v1"
LLM_MODEL="openai/gpt-oss-20b"
```

El programa carga `.env` automáticamente. Las variables que ya estén exportadas
en la terminal tienen prioridad sobre ese archivo.

Para mantener el demo ágil, el agente usa esfuerzo de razonamiento bajo cuando el
proveedor lo admite y permite hasta 512 tokens por respuesta. Si una consulta no
está cubierta por las FAQs, explica que esa información no figura en las
preguntas frecuentes del evento.

## Ejecutar

```bash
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

El agente usa una clasificación de intención basada en el significado y el
contexto reciente para reconocer interacción social; no depende de una lista de
saludos. Las preguntas sustantivas se responden solo con las FAQs.

## Verificación

```bash
go test ./...
go vet ./...
```

Antes de entregar, graba un video corto sin narración mostrando el arranque, una
pregunta respondible, una pregunta fuera del archivo, varias preguntas y la
salida del programa.
