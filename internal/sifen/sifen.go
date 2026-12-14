// Package sifen reconoce una factura electrónica por el código QR de su KuDE, sin leer el texto
// del comprobante: el QR trae el CDC, que identifica al emisor, el número y la fecha.
package sifen

import (
	"bytes"
	"image"
	"image/draw"
	_ "image/jpeg" // fotos de Telegram
	_ "image/png"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"

	"github.com/mmallorquin/bot-marangatu-facturas/internal/invoice"
)

// maxPixels acota la memoria: buscar el QR usa unos pocos bytes por píxel. Una imagen más
// grande sigue el camino de siempre (la lee el modelo).
const maxPixels = 16_000_000

// zooms son los aumentos con los que se busca el QR, en orden. En la foto de un ticket entero el QR
// queda chico (2 o 3 píxeles por módulo) y el lector no lo encuentra; agrandada sí. Medido con
// fotos reales de Telegram de 960×1280: sin aumento se leyó 1 de 5 QR, con ×2 y ×3 se leyeron 3.
var zooms = []int{1, 2, 3}

// totalParam es el parámetro de la URL del QR con el total de la operación.
const totalParam = "dTotGralOpe"

var cdcCandidate = regexp.MustCompile(`\d{44}`)

// Receipt es lo que el QR dice de una factura electrónica.
type Receipt struct {
	CDC   invoice.CDC
	Total int64 // 0 si el QR no lo trae
}

// ReadQR busca en la imagen un QR con un CDC válido. Devuelve false si no hay QR, si no se puede
// leer o si lo que trae no es un CDC: en esos casos el comprobante sigue el camino de siempre.
func ReadQR(data []byte) (Receipt, bool) {
	text, ok := decodeQR(data)
	if !ok {
		return Receipt{}, false
	}
	cdc, ok := findCDC(text)
	if !ok {
		return Receipt{}, false
	}
	return Receipt{CDC: cdc, Total: totalOf(text)}, true
}

func decodeQR(data []byte) (string, bool) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width*cfg.Height > maxPixels {
		return "", false
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", false
	}
	gray := image.NewGray(image.Rect(0, 0, cfg.Width, cfg.Height))
	draw.Draw(gray, gray.Bounds(), img, img.Bounds().Min, draw.Src)
	for _, zoom := range zooms {
		if cfg.Width*cfg.Height*zoom*zoom > maxPixels {
			break
		}
		if text, ok := decodeGray(enlarge(gray, zoom)); ok {
			return text, true
		}
	}
	return "", false
}

func decodeGray(gray *image.Gray) (string, bool) {
	source := gozxing.NewLuminanceSourceFromImage(gray)
	hints := map[gozxing.DecodeHintType]interface{}{gozxing.DecodeHintType_TRY_HARDER: true}
	// Dos formas de pasar la foto a blanco y negro: la primera rinde mejor con sombras, la segunda con poco contraste.
	for _, binarizer := range []gozxing.Binarizer{gozxing.NewHybridBinarizer(source), gozxing.NewGlobalHistgramBinarizer(source)} {
		bitmap, err := gozxing.NewBinaryBitmap(binarizer)
		if err != nil {
			continue
		}
		if result, err := qrcode.NewQRCodeReader().Decode(bitmap, hints); err == nil {
			return result.GetText(), true
		}
	}
	return "", false
}

// enlarge agranda la imagen zoom veces con interpolación bilineal, que conserva los bordes del QR
// mejor que repetir píxeles.
func enlarge(src *image.Gray, zoom int) *image.Gray {
	if zoom == 1 {
		return src
	}
	srcW, srcH := src.Bounds().Dx(), src.Bounds().Dy()
	dst := image.NewGray(image.Rect(0, 0, srcW*zoom, srcH*zoom))
	for y := range dst.Bounds().Dy() {
		y0 := y / zoom
		y1 := min(y0+1, srcH-1)
		fy := float64(y%zoom) / float64(zoom)
		for x := range dst.Bounds().Dx() {
			x0 := x / zoom
			x1 := min(x0+1, srcW-1)
			fx := float64(x%zoom) / float64(zoom)
			top := float64(src.Pix[y0*src.Stride+x0])*(1-fx) + float64(src.Pix[y0*src.Stride+x1])*fx
			bottom := float64(src.Pix[y1*src.Stride+x0])*(1-fx) + float64(src.Pix[y1*src.Stride+x1])*fx
			dst.Pix[y*dst.Stride+x] = uint8(top*(1-fy) + bottom*fy)
		}
	}
	return dst
}

// findCDC devuelve el primer número de 44 dígitos que es un CDC coherente: fecha válida y los dos
// dígitos verificadores (el del RUC del emisor y el del CDC) correctos. Con esas tres condiciones
// un QR de otra cosa (un pago, un enlace) no pasa por factura electrónica.
func findCDC(text string) (invoice.CDC, bool) {
	for _, digits := range cdcCandidate.FindAllString(text, -1) {
		cdc, err := invoice.ParseCDC(digits)
		if err == nil && cdc.CheckDigitOK() && cdc.RUCCheckDigit == invoice.CheckDigit(cdc.RUCBase) {
			return cdc, true
		}
	}
	return invoice.CDC{}, false
}

// totalOf lee el total de la URL del QR. Es un dato de cortesía para el mensaje: si no está o no
// se entiende, vale 0 y no se muestra.
func totalOf(text string) int64 {
	parsed, err := url.Parse(strings.TrimSpace(text))
	if err != nil {
		return 0
	}
	whole, _, _ := strings.Cut(parsed.Query().Get(totalParam), ".")
	total, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || total < 0 {
		return 0
	}
	return total
}
