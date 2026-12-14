// Package telegram contiene la lógica del bot de Telegram.
package telegram

import (
	"slices"
	"strings"

	"github.com/go-telegram/bot/models"

	"github.com/mmallorquin/bot-marangatu-facturas/internal/invoice"
)

const (
	WelcomeMessage = "👋 ¡Hola! Soy el bot de facturas para Marangatu.\n\n" +
		"Mandame una foto de tu factura (o el PDF): la leo, la revisás y la guardás. Podés mandar varias juntas.\n\n" +
		"En Menú tenés Mis facturas, Exportar, Ajustes y Ayuda. Tu RUC lo configurás cuando quieras exportar."
	UsageMessage = "📸 Mandame una foto o PDF completo de la factura. Revisá los datos y tocá Guardar; si hay algo mal, tocá Corregir.\n" +
		"Se procesa una factura por archivo. Si un PDF reúne varias, separalas antes de enviarlo.\n\n" +
		"/facturas — pendientes, guardadas y totales. Abrí una factura para revisarla o corregirla, y usá las flechas para ver otros meses o años.\n" +
		"/exportar — elegí un período, revisá el resumen y descargá ZIP, CSV o Excel.\n" +
		"/ajustes — tu RUC, impuestos, registro 955/956, guardado automático, recordatorios y borrado de datos.\n" +
		"/estado — cuántos archivos recibí, cuáles están en espera o con error, y reintentarlos.\n" +
		"Si el comprobante trae un código QR, es electrónico: lo reconozco solo y no hay nada que cargar. En un ticket largo, sacale la foto de cerca al QR.\n" +
		"/cancelar — salir de una corrección o configuración.\n\n" +
		"Los comandos anteriores siguen disponibles: /resumen, /pendientes, /ruc, /imputar, /registro, /autoguardar, /recordatorios y /borrar_mis_datos.\n\n" +
		"El bot no presenta tus registros ante la DNIT.\n" + presentationHint + "\n" + retentionHint
	HelpMessage              = "Mandame una foto de la factura 📸 o el PDF 📄 y la leo por vos. Para ver las opciones, tocá Menú junto al campo de mensaje."
	ReadingMessage           = "⏳ Leyendo tu factura…"
	ReadingAlbumMessage      = "⏳ Leyendo tus facturas… Primero te muestro las que salen bien y, al final, de a una las que hay que revisar."
	ReadErrorMessage         = "😕 No pude leer la factura en este momento. Probá de nuevo en un rato."
	NotInvoiceMessage        = "🤔 No parece una factura. Mandame una foto donde se vea el comprobante completo."
	UnsupportedFormatMessage = "Por ahora leo fotos e imágenes JPG, PNG o WEBP, y archivos PDF. Mandá la factura como foto 📸 o como PDF 📄"
	TooLargeMessage          = "El archivo es muy pesado (máximo 10 MB). Mandá la factura como foto normal 📸"
	RetakeTip                = "📸 Tip: sacá la foto de nuevo con buena luz, de frente y con la factura completa."

	SavedNote        = "💾 Guardada."
	DuplicateNote    = "⚠️ Ya tenías guardada esta factura."
	AutoSavedNote    = "💾 Guardada automáticamente. Si algo no está bien, tocá Deshacer."
	UndoneNote       = "↩️ Listo, no está guardada. Corregila, guardala o descartala."
	AlreadySavedNote = "⚠️ Ya tenés guardada esta factura (mismo RUC, timbrado y número). Si es otra, corregí el número; si no, descartala."
	ElectronicNote   = "ℹ️ Es una factura electrónica (tiene CDC): no va en el ZIP. Guardala igual para verla en tu /resumen. " +
		"Obtenela en Marangatu y revisá su imputación: si no se imputó automáticamente, debés hacerlo allí."
	DiscardedMessage = "🗑️ Factura descartada."
	// NextPendingHeader encabeza la siguiente factura pendiente que se muestra tras guardar o descartar una.
	NextPendingHeader = "📥 Siguiente pendiente (%s %d):\n\n"
	CDCClearedNote    = "🧾 Quité el CDC: se tratará como factura física y va a entrar en el ZIP. " +
		"Si en realidad es electrónica, Marangatu ya la tiene y podría quedar duplicada."
	RUCAppliedAnswer       = "✅ RUC corregido"
	RUCFromCDCNote         = "🔎 Corregí el dígito verificador del RUC con el que figura en el CDC de la factura."
	RUCFromHistoryNote     = "🔎 El RUC no se leía bien: usé el de las facturas que ya guardaste de este emisor."
	NoSourceAlert          = "No tengo la foto de esta factura (se leyó con una versión anterior). Mandala de nuevo si querés releerla."
	PhotoGoneAlert         = "Telegram ya no tiene esa foto. Mandala de nuevo."
	PhotoGoneMessage       = "😕 No pude volver a bajar la foto: Telegram ya no la tiene. Mandala de nuevo para releerla."
	RereadingAnswer        = "⏳ Releyendo…"
	AlreadyRereadingAnswer = "⏳ Ya la estoy releyendo…"
	RereadLimitAlert       = "Ya releí esta factura dos veces. Si sigue mal, corregí el campo a mano o sacá otra foto con más luz."
	RereadSameMessage      = "🔁 Relectura %s: leyó lo mismo en todos los campos. Si algo sigue mal, corregilo a mano o sacá otra foto."
	NoRereadAlert          = "No hay una relectura para aplicar. Tocá Releer primero."
	RereadAppliedAnswer    = "✅ Aplicado"
	FixBeforeSavingAlert   = "⚠️ Corregí los datos marcados antes de guardar."
	NoLongerEditableAlert  = "Esta factura ya fue guardada o descartada."
	NotSavedAnymoreAlert   = "Esa factura ya no está guardada."
	DeletedMessage         = "🗑️ Factura borrada."
	CancelledMessage       = "Listo, cancelé la corrección."
	NothingToCancel        = "No había ninguna corrección pendiente."
	StoreErrorMessage      = "😕 No pude guardar los cambios. Probá de nuevo."
	SavedAnswer            = "✅ Guardada"
	retryOrCancelHint      = "Probá de nuevo o escribí /cancelar."

	// RG DNIT 12/2024: importar o generar el ZIP no confirma la presentación.
	presentationHint = "⚠️ Importar el ZIP no confirma la presentación. Revisá los registros y su imputación en Marangatu; " +
		"después debés confirmar el período para obtener el Talón de Presentación."
	retentionHint  = "Conservá los comprobantes físicos por el plazo de prescripción del impuesto."
	noMovementHint = "Que el bot no tenga facturas no significa que no hubo operaciones. " +
		"Si realmente no tuviste movimiento y te corresponde presentar, confirmalo como «sin movimiento» en Marangatu."
)

// Comandos del bot.
const (
	summaryCommand = "/resumen"
	cancelCommand  = "/cancelar"
	helpCommand    = "/ayuda"
)

// valueHints ayuda a escribir cada campo en el formato correcto.
var valueHints = map[string]string{
	invoice.FieldIssuerRUC: "ej. 80012345-6",
	invoice.FieldTimbrado:  "8 dígitos",
	invoice.FieldNumber:    "ej. 001-001-0001234",
	invoice.FieldDate:      "DD/MM/AAAA",
	invoice.FieldCondition: "contado o crédito",
	invoice.FieldCDC:       "44 dígitos, o \"no\" si la factura no es electrónica",
	invoice.FieldType:      "factura, ticket, nota de crédito, nota de débito o autofactura",
}

const amountHint = "solo números, ej. 150.000"

const (
	startCommand = "/start"

	// Telegram permite descargar hasta 20 MB; una foto de factura no necesita más de 10.
	maxImageBytes = 10 << 20

	// Telegram convierte las fotos comprimidas siempre a JPEG.
	photoMimeType = "image/jpeg"
)

// Formatos que aceptan los modelos con visión. El PDF es común en facturas que llegan por email.
var supportedMimeTypes = []string{"image/jpeg", "image/png", "image/webp", pdfMimeType}

const pdfMimeType = "application/pdf"

// ReplyForText decide qué responder a un mensaje de texto que no es un comando del flujo.
func ReplyForText(text string) string {
	switch commandOf(text) {
	case startCommand:
		return WelcomeMessage
	case helpCommand, "/help":
		return UsageMessage
	}
	return HelpMessage
}

// commandOf devuelve el comando de un mensaje ("/start@NombreDelBot x" → "/start"), o "".
func commandOf(text string) string {
	fields := strings.Fields(text)
	if len(fields) == 0 || !strings.HasPrefix(fields[0], "/") {
		return ""
	}
	command, _, _ := strings.Cut(fields[0], "@")
	return strings.ToLower(command)
}

// askValueMessage pide el valor correcto de un campo.
func askValueMessage(field string) string {
	hint, ok := valueHints[field]
	if !ok {
		hint = amountHint
		if field == invoice.FieldIssuerName {
			hint = "como figura en la factura"
		}
	}
	return "✏️ Escribí el valor correcto para " + fieldLabel(field) + " (" + hint + "):"
}

type imageKind int

const (
	notAnImage imageKind = iota
	imageSupported
	imageUnsupported
	imageTooLarge
)

// imageFile identifica el archivo de Telegram a descargar.
type imageFile struct {
	fileID       string
	fileUniqueID string // identifica el archivo aunque cambie su file_id
	mimeType     string
}

// imageFileOf detecta si el mensaje trae una imagen que podemos leer.
func imageFileOf(msg *models.Message) (imageFile, imageKind) {
	if len(msg.Photo) > 0 {
		photo := largestPhoto(msg.Photo)
		return imageFile{fileID: photo.FileID, fileUniqueID: photo.FileUniqueID, mimeType: photoMimeType}, imageSupported
	}

	doc := msg.Document
	switch {
	case doc == nil:
		return imageFile{}, notAnImage
	case !slices.Contains(supportedMimeTypes, doc.MimeType):
		return imageFile{}, imageUnsupported
	case doc.FileSize > maxImageBytes:
		return imageFile{}, imageTooLarge
	default:
		return imageFile{fileID: doc.FileID, fileUniqueID: doc.FileUniqueID, mimeType: doc.MimeType}, imageSupported
	}
}

// largestPhoto elige la versión de mayor resolución (mejor para leer números chicos).
func largestPhoto(sizes []models.PhotoSize) models.PhotoSize {
	return slices.MaxFunc(sizes, func(a, b models.PhotoSize) int {
		return a.Width*a.Height - b.Width*b.Height
	})
}
