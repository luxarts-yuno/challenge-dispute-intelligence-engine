# challenge-dispute-intelligence-engine

Activo
BACKEND
La Crisis de los Contracargos: Construye el Motor de Inteligencia de Disputas de NovaMart

## La Situación

NovaMart, un marketplace de electrónica en rápido crecimiento que opera en Brasil, Colombia y México, enfrenta un problema serio. En el último trimestre, su tasa de contracargos subió del 0,4% al 1,8% — peligrosamente cerca del umbral del 2% a partir del cual los procesadores de pago comienzan a imponer multas o incluso cancelar cuentas de comerciantes.

La directora de operaciones, Sofía, descubrió que el problema va más allá del fraude. Los clientes están iniciando contracargos por órdenes legítimas porque:

- No reconocen el descriptor en el resumen de su tarjeta de crédito
- Devolvieron un artículo pero el reembolso tardó demasiado, por lo que disputaron en su lugar
- Recibieron un envío parcial y no se dieron cuenta de que estaba dividido en dos entregas
- Se confundieron con la conversión de moneda (cobrado en USD pero esperaban BRL/COP/MXN)

Lo peor es que NovaMart tiene evidencia para disputar el 60-70% de estas discrepancias (confirmaciones de entrega, transcripciones de atención al cliente, seguimiento de devoluciones), pero las procesa manualmente en hojas de cálculo. Para cuando reúnen la evidencia, ya se perdió el plazo de respuesta a la disputa (típicamente 7-10 días desde la notificación), y automáticamente pierden.

**Tu misión:** Construir un sistema backend que ingiera datos de transacciones y contracargos, analice patrones de disputas y ayude a NovaMart a priorizar qué contracargos combatir y cuándo actuar.

---

## Contexto del Dominio: Entendiendo los Contracargos

Si eres nuevo en pagos, esto es lo que necesitas saber:

### ¿Qué es un Contracargo?

Un contracargo es una reversión forzada de un pago con tarjeta iniciada por el cliente a través de su banco (el emisor). A diferencia de un reembolso (que el comerciante procesa voluntariamente), un contracargo es una disputa involuntaria que omite al comerciante por completo.

Cuando ocurre un contracargo:

1. El cliente contacta a su banco alegando que el cargo fue fraudulento, no autorizado, o que el producto/servicio no fue entregado según lo prometido
2. El banco emisor (banco del cliente) revierte el pago de inmediato y notifica al banco adquirente (banco del comerciante)
3. El comerciante recibe una notificación de contracargo con un código de motivo que explica el porqué (ej.: "fraude", "producto no recibido", "producto no conforme a la descripción", "procesamiento duplicado")
4. El comerciante tiene un plazo de disputa (típicamente 7-10 días) para presentar evidencia que pruebe que la transacción fue legítima
5. Si el comerciante gana, recupera el dinero; si pierde o supera el plazo, pierde los fondos Y paga una tarifa por contracargo ($15-$100 por disputa)

### ¿Por Qué Importan los Contracargos?

- **Pérdida financiera directa:** Ingresos perdidos + tarifas por contracargo + costos operativos
- **Daño reputacional:** Tasas altas de contracargos (>1%) señalan riesgo a los procesadores de pago
- **Riesgo de cancelación de cuenta:** La mayoría de los procesadores cancelan comerciantes que superan el 2% de tasa de contracargos
- **Restricciones de categoría:** Los procesadores pueden categorizarte como "alto riesgo" y aumentar las tarifas

### Códigos de Motivo Comunes (simplificados para este desafío)

- **Fraude (Código F):** "Yo no hice esta compra" o "Me robaron la tarjeta"
- **No Recibido (Código NR):** "Nunca recibí el producto"
- **No Conforme a la Descripción (Código NAD):** "El producto estaba roto/era incorrecto/era falso"
- **Duplicado (Código D):** "Me cobraron dos veces por lo mismo"
- **Crédito No Procesado (Código CNP):** "Lo devolví pero nunca recibí el reembolso"
- **No Reconocido (Código U):** "No reconozco este cargo en mi resumen"

### Disputas Ganables vs. No Ganables

Algunos contracargos son ganables si tienes evidencia sólida:

- **Fraude:** Si tienes prueba de entrega en la dirección del titular, autenticación 3DS, o comunicación del cliente reconociendo la recepción
- **No Recibido:** Confirmación de entrega con firma, seguimiento que muestra "entregado"
- **No Conforme a la Descripción:** Fotos del producto, reconocimiento de política de devoluciones, transcripción de atención al cliente
- **Duplicado:** Prueba de que los cargos fueron por órdenes separadas con diferentes IDs de orden
- **Crédito No Procesado:** El reembolso fue emitido (mostrar ID de transacción y fecha)

Algunos son mucho más difíciles de ganar:

- Fraude real (la tarjeta fue genuinamente robada)
- Fraude amigable donde el cliente miente pero careces de prueba irrefutable
- Casos donde efectivamente fallaste en entregar o reembolsar

---

## Requisitos Funcionales

Construye un servicio backend que proporcione las siguientes capacidades:

### 1. Análisis de Contracargos y Puntuación de Riesgo

El sistema debe ingerir un conjunto de datos de transacciones y contracargos asociados, luego analizar patrones para ayudar a NovaMart a entender:

- Qué códigos de motivo son más comunes en sus disputas
- Qué productos, categorías o rangos de precio generan más contracargos
- Qué países o monedas se correlacionan con tasas de disputa más altas
- Patrones temporales (ej.: las disputas se disparan 30-45 días después de la compra)

Para cada contracargo, calcular una **puntuación de ganabilidad** (0-100) que estime la probabilidad de disputarlo con éxito, basándose en factores como:

- Días restantes hasta el plazo de la disputa
- Código de motivo (algunos son más ganables que otros)
- Si existe evidencia (confirmación de entrega, notas de atención al cliente, etc.)
- Monto de la transacción (los montos más altos pueden justificar más esfuerzo)

### 2. API de Cola de Prioridad

Exponer una API que el equipo de operaciones de NovaMart pueda consultar para recuperar contracargos ordenados por prioridad. La lógica de priorización debe equilibrar:

- **Puntuación de ganabilidad:** Enfocarse en las disputas que realmente puedes ganar
- **Impacto financiero:** Los montos de transacción más grandes tienen mayor prioridad
- **Urgencia:** Las disputas cercanas a su plazo obtienen la máxima prioridad

La API debe soportar filtrado (por código de motivo, país, rango de fechas) y opciones de ordenamiento.

### 3. Motor de Recomendación de Evidencia

Para un contracargo dado, el sistema debe recomendar qué tipos de evidencia serían más efectivos según el código de motivo. Por ejemplo:

- **Fraude (F):** Recomendar: confirmación de entrega, registros de autenticación 3DS, coincidencia de dirección IP con dirección de facturación
- **No Recibido (NR):** Recomendar: número de seguimiento, firma de entrega, confirmación del transportista
- **No Conforme a la Descripción (NAD):** Recomendar: fotos del producto, política de devoluciones, transcripción de atención al cliente
- **Crédito No Procesado (CNP):** Recomendar: ID de transacción de reembolso, fecha de reembolso, confirmación bancaria

---

## Objetivos Adicionales

Si el tiempo lo permite (se espera y acepta la finalización parcial):

### Objetivo Adicional A: Detección de Patrones de Fraude

Identificar grupos de contracargos sospechosos que puedan indicar fraude coordinado, como:

- Múltiples disputas del mismo cliente dentro de un período de tiempo corto
- Múltiples disputas por el mismo SKU de producto o categoría de diferentes clientes
- Disputas desde la misma dirección de facturación o rango de IP

Marcar estos patrones en la respuesta de la API.

### Objetivo Adicional B: Simulación de Impacto Financiero

Proporcionar un endpoint que estime el impacto financiero de diferentes estrategias:

- "¿Qué pasa si combatimos todos los contracargos con ganabilidad > 70%?"
- "¿Qué pasa si reembolsamos automáticamente todas las disputas menores a $50?"

Mostrar montos de recuperación proyectados, tarifas ahorradas y tiempo de inversión requerido.

---

## Datos de Prueba

Tu solución necesitará datos realistas para desarrollar y demostrar. Crea o genera un conjunto de datos de prueba que incluya:

### Dataset de Transacciones

- Al menos 500 transacciones que abarquen 90 días
- Mix de países: Brasil (BRL), Colombia (COP), México (MXN)
- Montos de transacción que van de $10 a $2.000 USD equivalente
- Categorías de productos: Electrónica, Accesorios, Artículos para el Hogar
- Incluir: ID de transacción, ID de cliente, monto, moneda, país, categoría de producto, timestamp, estado de entrega

### Dataset de Contracargos

- Al menos 50 contracargos vinculados a las transacciones anteriores (aproximadamente 10% de tasa de disputa para pruebas)
- Distribuidos entre códigos de motivo: Fraude (30%), No Recibido (25%), No Conforme a la Descripción (20%), Duplicado (10%), Crédito No Procesado (10%), No Reconocido (5%)
- Cada contracargo debe incluir: ID de contracargo, ID de transacción vinculada, código de motivo, fecha de disputa, fecha límite (7-10 días después de la fecha de disputa)
- Asignar aleatoriamente si existe evidencia (confirmación de entrega: 60% sí, notas de atención al cliente: 40% sí, etc.)

Puedes usar herramientas de IA, scripts o generadores de datos simulados para crear este dataset.

---

## Cómo ejecutar el servicio

### Prerequisitos

- Go 1.22+

### 1. Generar los datos de prueba

```bash
go run ./scripts/seed/
```

Genera dos archivos JSON en `data/`:
- `data/transactions.json` — 500 transacciones que abarcan 90 días en BR, CO y MX
- `data/chargebacks.json` — ~50 contracargos con distribución de códigos de motivo y evidencia

El script utiliza una semilla aleatoria fija (`42`), por lo que el resultado es determinístico.

### 2. Levantar el servidor

```bash
go run ./cmd/server/
```

El servidor escucha en el puerto `8080` por defecto. Se puede cambiar con la variable de entorno `PORT`:

```bash
PORT=9090 go run ./cmd/server/
```

### 3. Compilar el binario

```bash
go build -o dispute-engine ./cmd/server/
./dispute-engine
```

---

## Referencia de la API

Todas las rutas tienen el prefijo `/v1`.

### `GET /v1/chargebacks`

Devuelve la cola de contracargos ordenada por prioridad. Soporta filtrado, ordenamiento y paginación.

**Query parameters:**

| Parámetro | Tipo | Descripción |
|-----------|------|-------------|
| `reason_code` | string | Filtrar por código de motivo: `F`, `NR`, `NAD`, `D`, `CNP`, `U` |
| `country` | string | Filtrar por país: `BR`, `CO`, `MX` |
| `date_from` | string | Disputas a partir de esta fecha (`YYYY-MM-DD`) |
| `date_to` | string | Disputas hasta esta fecha (`YYYY-MM-DD`) |
| `sort_by` | string | Orden: `priority` (default), `winnability`, `amount`, `deadline` |
| `page` | int | Número de página, default `1` |
| `limit` | int | Resultados por página, default `20`, máx `100` |

**Ejemplo:**
```bash
curl "http://localhost:8080/v1/chargebacks?reason_code=F&country=MX&sort_by=amount&limit=5"
```

---

### `GET /v1/chargebacks/:id`

Devuelve un contracargo individual con sus puntajes de ganabilidad y prioridad, la transacción vinculada y una lista de recomendaciones de evidencia según el código de motivo.

**Ejemplo:**
```bash
curl http://localhost:8080/v1/chargebacks/CB-00001
```

---

### `GET /v1/analysis`

Devuelve estadísticas agregadas sobre todos los contracargos:

- Total de contracargos y monto total en riesgo (USD)
- Puntaje de ganabilidad promedio
- Distribución de códigos de motivo (cantidad, %, monto total)
- Categorías con mayor volumen de disputas
- Tasas de disputa por país
- Patrones temporales (días entre compra y disputa, agrupados en rangos)

**Ejemplo:**
```bash
curl http://localhost:8080/v1/analysis
```

---

### `GET /v1/fraud-patterns`

Detecta grupos de contracargos sospechosos usando dos heurísticas:

- **`repeated_customer`** — un cliente con 3 o más disputas dentro de una ventana de 30 días (severidad: alta)
- **`category_spike`** — una categoría de producto con 5 o más disputas de al menos 3 clientes distintos en una ventana de 14 días (severidad: media)

**Ejemplo:**
```bash
curl http://localhost:8080/v1/fraud-patterns
```

---

### `POST /v1/simulation`

Estima el impacto financiero de una estrategia de gestión de disputas.

**Estrategias:**

| Estrategia | Campo | Descripción |
|------------|-------|-------------|
| `fight_above` | `threshold` (float) | Disputar todos los contracargos con `winnability_score >= threshold` |
| `refund_below` | `amount` (float) | Reembolsar proactivamente todas las disputas donde `transaction.amount <= amount` |

**Campos de respuesta:** `chargebacks_affected`, `projected_recovery_usd`, `fees_saved_usd`, `total_benefit_usd`, `estimated_win_rate_percent`.

**Ejemplos:**
```bash
# Disputar todo lo que tenga ganabilidad >= 70%
curl -X POST http://localhost:8080/v1/simulation \
  -H "Content-Type: application/json" \
  -d '{"strategy":"fight_above","threshold":70}'

# Reembolsar automáticamente disputas menores a $50 para evitar la tarifa de contracargo
curl -X POST http://localhost:8080/v1/simulation \
  -H "Content-Type: application/json" \
  -d '{"strategy":"refund_below","amount":50}'
```

---

## Decisiones de diseño

### Arquitectura

Arquitectura Go en capas con separación clara de responsabilidades:

```
domain      → tipos planos, sin lógica
repository  → almacenamiento en memoria, orientado a interfaces
service     → toda la lógica de negocio
controller  → parseo HTTP y serialización de respuestas
middleware  → logging de requests y recuperación de panics
```

Las interfaces se definen en cada límite de capa, lo que facilita el testing unitario sin necesidad de frameworks de mocking.

### Almacenamiento

Mapas en memoria (`map[string]*domain.T`). No se requiere base de datos externa. Los datos se cargan al iniciar el servidor desde los archivos JSON generados por el script de seed.

### Puntaje de Ganabilidad (0–100)

Comienza desde un puntaje base por código de motivo y aplica bonificaciones aditivas:

| Factor | Bonus |
|--------|-------|
| Puntaje base (código de motivo) | 35–75 |
| `delivery_confirmation` | +15 |
| `three_ds_auth` | +20 |
| `tracking_number` presente | +12 |
| `customer_service_notes` | +10 |
| `product_photos` | +10 |
| `refund_transaction_id` presente | +20 |
| Monto de transacción ≥ $1000 | +10 |
| Monto de transacción ≥ $500 | +5 |
| Días restantes < 1 | −20 |
| Días restantes < 2 | −10 |
| Días restantes > 7 | +5 |

El puntaje se acota al rango `[0, 100]`.

### Puntaje de Prioridad

Puntaje compuesto para ordenar la cola, balanceando tres señales:

```
prioridad = (ganabilidad × 0.4) + (impacto_financiero × 0.3) + (urgencia × 0.3)
```

- **Impacto financiero** se normaliza como `monto / 2000 × 100`
- **Urgencia** es `(10 − días_restantes) / 10 × 100`, acotado a `[0, 100]`

### Recomendaciones de Evidencia

Un mapa estático indexado por código de motivo devuelve una lista ordenada de tipos de evidencia (`high` / `medium` prioridad). La lista es idéntica para todos los contracargos del mismo código de motivo — sin ML, completamente determinístico.

### Detección de Fraude

Dos heurísticas implementadas en `fraud_service.go`:

1. **Cliente repetido** — algoritmo de clustering con ventana deslizante sobre fechas de disputa. Marca cualquier cliente con ≥ 3 disputas en un período de 30 días.
2. **Spike por categoría** — mismo algoritmo con ventana de 14 días, ≥ 5 disputas, requiriendo ≥ 3 clientes distintos para evitar confundir a un único usuario abusivo con un patrón a nivel categoría.

### Simulación

La estrategia `fight_above` estima la recuperación de ingresos como `monto × (ganabilidad / 100)` por disputa, más la tarifa de contracargo evitada ($50 fijo). La estrategia `refund_below` contabiliza únicamente el ahorro en tarifas, ya que los reembolsos proactivos no recuperan ingresos pero eliminan el costo de la disputa.

### Datos de Prueba

Generados de forma determinística con semilla `42` en `math/rand`. Las fechas de disputa se calculan como un offset aleatorio (5–60 días) después del timestamp de la transacción, dando distribuciones de patrones temporales realistas visibles en `GET /v1/analysis`.
