# Tareas

Estado al 13 de diciembre de 2026. Lo hecho está en `main` y en producción, salvo donde dice otra cosa.

## Hecho

**Extracción (la primera pieza)**
- [x] Foto o PDF por Telegram → lectura con un modelo de visión → mensaje con los datos para confirmar o corregir.
- [x] Campos: RUC del emisor, razón social, timbrado, número, fecha, condición, total, gravadas, IVA 10 %, IVA 5 %, exentas y CDC.
- [x] Un campo que no se lee vuelve vacío y marcado como dudoso; el bot no completa datos por su cuenta.
- [x] Una imagen que no es un comprobante recibe un mensaje claro y no se guarda nada.
- [x] Secretos solo por variables de entorno, con `.env.example`.

**Revisión y guardado**
- [x] Corregir cada dato con un toque, ver la foto, releer, guardado automático de las que cierran.
- [x] Lotes: primero las que salen bien, al final las que hay que revisar, cada una con su foto.
- [x] Segunda lectura automática cuando el RUC, el timbrado o el número no cierran.
- [x] Detección de duplicados y validación de montos, RUC y CDC.

**Exportación**
- [x] ZIP de compras para importar en Marangatu (RG 90), más CSV y Excel. El bot no se conecta a Marangatu ni presenta nada.

**Operación**
- [x] Archivos recibidos durables: sobreviven a un reinicio y no se leen dos veces.
- [x] Cupo diario por chat, tope de salida del modelo, aviso al administrador si falta saldo.
- [x] Tests, CI y despliegue automático con respaldo previo.

**Medición de la lectura** (rama `feat/fixtures-esperado`, sin subir)
- [x] `comparar` mide aciertos contra un `esperado.json` y separa los campos mal leídos de los vacíos.
- [x] 10 imágenes ficticias en `tests/fixtures/` con sus valores esperados y el script que las dibuja.
- [x] `-minimo N` para exigir una cantidad de fotos con todos los campos bien.
- [x] Corrida con el modelo real el 13/12/2026: `google/gemini-3.1-flash-lite` acertó 10 de 10 en `tests/fixtures` (USD 0,0099, 2,3 s por foto). Son dibujos nítidos, no fotos reales.

## Pendiente

**Para cerrar esta pieza**
- [ ] Armar un `esperado.json` local con fotos reales en `facturas/` para medir el acierto de verdad.
- [ ] Confirmar qué modelo usa producción (`OPENROUTER_MODEL`) y compararlo con el modelo por defecto.

**Validación, antes de más código** (ver `docs/evaluacion-mercado-2026-11-26.md`)
- [ ] Contar, con 10 contribuyentes y 3 contadores, cuántas de sus facturas del mes son papel y cuántas electrónicas.
- [ ] Probar al contador como cliente y pedirle un precio.
- [ ] Leer las métricas de uso de producción.

**Producto**
- [ ] B03: conciliación completa al exportar (guardadas, incluidas, excluidas y pendientes).
- [ ] B07: confirmar el cambio de RUC cuando el chat ya tiene facturas.
- [ ] Probar en Telegram real la revisión fluida y las correcciones del 20/11.

**Operación**
- [ ] Instalar a mano en el servidor el receptor de despliegues, la unidad de systemd y `ADMIN_CHAT_ID`.
- [ ] Respaldo diario fuera del servidor y una restauración de prueba.
- [ ] Aviso externo si el bot se cae.

## Fuera de alcance por ahora
- WhatsApp, cobro, varios contribuyentes por cuenta y carga automática en Marangatu.
