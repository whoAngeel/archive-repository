# archive-repository — plan

Proyecto personal de práctica. Objetivo: entender a fondo cómo se construye
un sistema de almacenamiento de archivos propio (subida, dedup vía CAS,
streaming sin cargar todo en RAM, resumable uploads) usando Go y design
patterns, como preparación para un feature futuro en el trabajo (migración
de Directus Files a storage propio — **no definido aún**, este proyecto no
es ese código, es la práctica previa).

Sin dependencias externas de storage (nada de MinIO/S3/Redis) — todo local:
disco + SQLite (o incluso solo JSON al inicio) para metadata. La idea es
sentir cada capa, no integrar SDKs de terceros.

Módulo: `github.com/whoAngeel/archive-repository`

---

## Lecciones ya aprendidas (de revisar `senda`, proyecto hermano pausado)

Evitar estos errores de entrada, ya identificados:

1. **No usar el multipart parser que buferiza en memoria.** `http.Request.FormFile` /
   frameworks como gin con `ParseMultipartForm` cargan el archivo entero en RAM
   (o temp file) antes de que tu código lo vea. Usar `multipart.Reader` (streaming
   real, `r.MultipartReader()` + `NextPart()`) desde el día 1.
2. **Lock/dedup check ANTES del trabajo caro**, no después. Si dos uploads del
   mismo contenido llegan a la vez, no deberían los dos hashear+escribir el
   archivo completo antes de coordinarse.
3. **Chequear si el blob ya existe (CAS) antes de escribir.** Si el hash ya
   está en el store, no reescribas — esa es la ganancia real de CAS.
4. **Propagar errores reales en pipes**, no cerrar limpio (`CloseWithError`,
   no `Close`) cuando algo falla a mitad de stream — sino el lado lector ve
   EOF normal en vez del error.

---

## Arquitectura de capas

```
handler (HTTP)  →  service (orquestación: hash, dedup, pipeline)  →  store (Strategy: dónde viven los bytes)
                                      ↓
                              metadata (DB: qué es cada blob)
```

- **`store`** — interfaz `Store` (Strategy pattern). `Put(io.Reader) (hash string, size int64, err error)`,
  `Get(hash string) (io.ReadCloser, error)`, `Delete(hash string) error`, `Exists(hash string) (bool, error)`.
  Implementación única al inicio: disco local, sharded por prefijo de hash
  (`/data/ab/cd/abcd1234...`).
- **`metadata`** — quién subió qué, nombre original, mimetype, refcount (para
  borrado seguro con dedup). SQLite simple.
- **`service`** — pipeline de upload: validar → streaming hash+write → dedup
  check → persistir metadata. Template Method candidato (pasos fijos, algunos
  configurables).
- **`handler`** — HTTP, multipart streaming real, límites de tamaño.

---

## Milestones (orden sugerido, cada uno cerrado y probado antes del siguiente)

### M1 — CAS store local, sin HTTP todavía
- `Store` interface + implementación disco local con sharding de directorio.
- `Put` hashea mientras escribe (un solo pass, `io.TeeReader`), sharding por
  hash, escritura atómica (`temp file + os.Rename`).
- Dedup: antes de mover a la ubicación final, `Exists(hash)` — si ya está,
  descartar el temp, no reescribir.
- Tests: subir mismo contenido 2 veces → 1 solo blob físico en disco.
- **Patrón**: Strategy (interfaz `Store` limpia, para poder cambiar impl. después).

### M2 — Metadata + refcounting
- SQLite: tabla `objects` (hash, size, refcount, created_at) y `files` (id,
  original_name, hash, uploaded_at) — separar identidad lógica (nombre que
  ve el usuario) de identidad física (hash).
- `Delete` de un `file` lógico decrementa refcount; blob físico se borra solo
  en refcount 0.
- Tests: 2 nombres lógicos apuntando al mismo hash, borrar uno no afecta al otro.

### M3 — HTTP handler con streaming real
- `net/http` puro (o gin, pero con `MultipartReader()`, no `FormFile`).
- `http.MaxBytesReader` para límite de tamaño antes de leer nada.
- Validación de tipo (magic bytes del contenido, no solo `Content-Type`
  header del cliente — ese lo controla el atacante).
- Test manual: subir archivo de 200MB con el proceso corriendo con límite de
  memoria bajo (`GOMEMLIMIT` o cgroup), confirmar que no hace OOM.

### M4 — Resumable upload
- Sesión de upload (`upload_id`, offset esperado, temp path) — estado en
  SQLite o in-memory al inicio.
- Endpoints estilo tus.io: crear sesión, `PATCH` con offset (append a temp
  file en esa posición), `HEAD` para consultar offset actual.
- Al completar: hash final (si se hasheó incremental durante los PATCH, ya
  está calculado) → pasa a flujo de M1 (dedup check + move a CAS).

### M5 (opcional, si da tiempo) — Decorator sobre Store
- `EncryptedStore{inner Store}` o `ValidatingStore{inner Store}` — capa
  transparente encima del store real, sin tocar el resto del pipeline.
- Practica Decorator con un caso de uso real, no de juguete.

---

## Nice-to-have (post M1-M4, orden libre según interés)

- **M5 Decorator sobre Store** (arriba) — encrypted/validating wrapper.
- **Concurrency lock en dedup** — profundizar lección #2: `sync.Mutex` por
  hash o `singleflight.Group` para coordinar 2 uploads simultáneos del mismo
  contenido, no solo check secuencial.
- **Garbage collection / integrity check** — walk store vs metadata: blobs
  huérfanos (refcount 0 sin borrar) o filas huérfanas (metadata sin blob).
- **CLI cliente** — cliente Go que hable el protocolo resumable (lado
  consumidor, no solo servidor).
- **Métricas básicas** — bytes ahorrados por dedup, conteo uploads,
  endpoint `/stats` sin librería externa.
- **Frontend sencillo** — HTML+JS vanilla (o htmx), sin framework pesado
  (nada de React/Vue — mantiene el foco en sentir la capa, no en tooling
  frontend). Form de upload con progress (usa el protocolo resumable de M4),
  lista de archivos subidos, visualización de dedup (mismo hash → mismo
  blob, mostrar refcount).

---

## Qué NO hacer en este proyecto (a propósito, por scope)

- Nada de red/distribución (sin múltiples nodos, sin replicación) — eso es
  otro tema, no el foco acá.
- Nada de MinIO/S3 SDK — el punto es sentir la capa que esas herramientas
  esconden.
- No optimizar prematuramente el sharding de directorios — 2 niveles de
  prefijo de hash alcanza para entender el concepto.
