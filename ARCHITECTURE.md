# Recorrido de una factura

1. cmd/bot conecta la configuración con internal/telegram. Allí se procesan mensajes, lotes y correcciones.
2. internal/reader define el contrato de lectura. internal/openrouter decodifica la respuesta conforme a schema.json.
3. internal/invoice valida campos y montos. La marca de duda debe sobrevivir a la decodificación aunque el valor tenga formato válido. Revisar también internal/telegram/autosave.go al modificar la política de guardado.
4. internal/store mantiene datos y eventos en SQLite. Conservar aislamiento entre usuarios e identidad de comprobantes. internal/marangatu prepara revisión y exportación por período.

## Verificación

El contrato sintético cubre el paso de respuesta JSON a clasificación de revisión. Para evaluar precisión real, comparar cada campo contra etiquetas revisadas de una muestra autorizada y anonimizada. Informar aciertos sobre total por campo, contando omisiones y errores. El consenso entre modelos de internal/benchmark no demuestra exactitud.

## Entrega

.github/workflows/tests.yml prueba los PR con permisos de lectura. En main, los eventos de push o ejecución manual habilitan el trabajo de producción después de las pruebas. Para una publicación autorizada revisar docs/deploy-oracle.md, la revisión anterior y cómo restaurarla.
