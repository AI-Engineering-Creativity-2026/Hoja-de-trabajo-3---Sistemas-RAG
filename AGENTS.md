# Guía para agentes: demo RAG de Parachute S.A.

## Propósito

Este repositorio contiene una demostración de terminal de un agente de preguntas
frecuentes (FAQ) para el evento de paracaidismo de Parachute S.A. en Guatemala.
El objetivo es implementar una arquitectura RAG mínima: cargar el archivo local
`FAQs_Parachute_SA_Guatemala_2026.txt` e incluir únicamente su información como
contexto del modelo.

## Requisitos funcionales

- Responder exclusivamente con información respaldada por el archivo de FAQs.
- Si el contexto no contiene la respuesta, indicar de forma clara que no se puede
  responder con la información disponible. No inventar ni complementar datos con
  conocimiento externo.
- Mantener una sesión interactiva que permita varias preguntas consecutivas.
- Finalizar de forma limpia cuando la persona escriba `Bye` (sin importar
  mayúsculas/minúsculas) o interrumpa el proceso con `Ctrl-C`.
- Conservar el archivo de FAQs como fuente de verdad. No cambiar sus contenidos
  para acomodar respuestas ni codificar sus respuestas manualmente en el código.

## Integración con modelos

- Usar un SDK y un lenguaje que sean compatibles con el esquema de la API de
  OpenAI. Se permite configurar un proveedor compatible, por ejemplo Groq o
  NVIDIA Build, mediante su URL base y su modelo.
- La referencia `https://github.com/openai/openai-openapi` publica una
  especificación OpenAPI 3.1 que describe autenticación, endpoints, parámetros y
  esquemas de solicitud y respuesta. Mantener las llamadas del proyecto alineadas
  con ese contrato mediante un SDK compatible.
- Mantener la configuración del proveedor fuera de la lógica RAG: como mínimo,
  URL base, nombre de modelo y clave deben ser configurables por variables de
  entorno.
- Incluir un mensaje de sistema que prohíba responder con información fuera del
  contexto proporcionado y que instruya reconocer límites de conocimiento.

## Seguridad

- Nunca agregar, imprimir ni versionar API keys, tokens, archivos `.env` reales
  ni credenciales de proveedores.
- Proveer únicamente un archivo de ejemplo (por ejemplo, `.env.example`) sin
  secretos y mantener `.env` ignorado por Git.
- Antes de preparar un commit, revisar los cambios para evitar secretos o datos
  sensibles.

## Flujo de trabajo (GitHub Flow)

- `main` es la rama estable y no debe recibir trabajo directo.
- Antes de empezar una tarea, consultar el estado y las ramas con `git status
  --short --branch` y `git branch -a`.
- Para cada característica, corrección, documentación o mantenimiento, crear una
  rama nueva desde `main` con un nombre descriptivo, por ejemplo
  `feat/terminal-rag`, `fix/bye-exit` o `docs/readme`.
- Mantener cada rama enfocada en una sola tarea. Verificar el cambio, hacer un
  commit claro y abrir un pull request hacia `main` antes de fusionar.
- No sobrescribir ni descartar cambios ajenos. Si el árbol de trabajo ya contiene
  cambios no relacionados, preservarlos y pedir dirección si impiden avanzar.

## Calidad y verificación

- Mantener el programa simple, legible y ejecutable desde la terminal.
- Manejar la ausencia de variables de entorno o errores del proveedor con mensajes
  comprensibles, sin exponer secretos.
- Probar como mínimo: una pregunta respondible desde las FAQs, una no respondible,
  varias preguntas en la misma sesión, `Bye` y `Ctrl-C`.
- Actualizar el README con la instalación, variables requeridas, ejecución y los
  límites de la demostración. El README no debe contener secretos.

## Entrega

- El repositorio final debe poder compartirse por enlace e incluir el código de la
  hoja de trabajo.
- Preparar un video corto, sin narración, que muestre la ejecución en terminal:
  inicio, consultas respondibles/no respondibles, múltiples preguntas y salida.
