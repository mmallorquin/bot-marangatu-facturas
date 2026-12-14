package sifen

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strconv"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"

	"github.com/mmallorquin/bot-marangatu-facturas/internal/invoice"
)

// TestCDC es un CDC ficticio y coherente: RUC 80000519-8, factura 001-001-0001234 del 20/09/2026.
func testCDC() string {
	body := "01" + "80000519" + "8" + "001" + "001" + "0001234" + "2" + "20260920" + "1" + "123456789"
	return body + strconv.Itoa(invoice.CheckDigit(body))
}

func kudeURL(cdc string) string {
	return "https://ekuatia.set.gov.py/consultas/qr?nVersion=150&Id=" + cdc + "&dFeEmiDE=323032362d30392d3230&dRucRec=1234567&dTotGralOpe=150000&dTotIVA=13636&cItems=3"
}

// ticketWithQR dibuja un ticket gris con el QR en una esquina, como en la foto de un KuDE.
func ticketWithQR(t *testing.T, text string) []byte {
	t.Helper()
	code, err := qrcode.NewQRCodeWriter().Encode(text, gozxing.BarcodeFormat_QR_CODE, 320, 320, nil)
	if err != nil {
		t.Fatal(err)
	}
	ticket := image.NewGray(image.Rect(0, 0, 640, 900))
	draw.Draw(ticket, ticket.Bounds(), image.NewUniform(color.Gray{Y: 235}), image.Point{}, draw.Src)
	draw.Draw(ticket, image.Rect(40, 520, 360, 840), code, image.Point{}, draw.Src)
	var out bytes.Buffer
	if err := png.Encode(&out, ticket); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestReadQRRecognizesAnElectronicInvoice(t *testing.T) {
	// Act
	got, ok := ReadQR(ticketWithQR(t, kudeURL(testCDC())))

	// Assert: todo sale del QR, sin leer el texto del ticket.
	if !ok {
		t.Fatal("un KuDE con su QR debía reconocerse como factura electrónica")
	}
	if got.CDC.RUC() != "80000519-8" || got.CDC.Number() != "001-001-0001234" || got.CDC.Date != "2026-09-20" || got.Total != 150_000 {
		t.Errorf("datos = %s %s %s total %d", got.CDC.RUC(), got.CDC.Number(), got.CDC.Date, got.Total)
	}
}

func TestReadQRWorksWithoutTheTotal(t *testing.T) {
	got, ok := ReadQR(ticketWithQR(t, "https://ekuatia.set.gov.py/consultas/qr?Id="+testCDC()))

	if !ok || got.Total != 0 {
		t.Errorf("sin total en el QR igual es electrónica: ok=%v total=%d", ok, got.Total)
	}
}

func TestReadQRRejectsWhatIsNotAValidCDC(t *testing.T) {
	wrongCheckDigit := testCDC()[:43] + strconv.Itoa((int(testCDC()[43]-'0')+1)%10)
	blank := image.NewGray(image.Rect(0, 0, 300, 300))
	var noQR bytes.Buffer
	if err := png.Encode(&noQR, blank); err != nil {
		t.Fatal(err)
	}
	cases := map[string][]byte{
		"QR de otra cosa":                ticketWithQR(t, "https://wa.me/595981000000"),
		"CDC con dígito verificador mal": ticketWithQR(t, kudeURL(wrongCheckDigit)),
		"imagen sin QR":                  noQR.Bytes(),
		"archivo que no es imagen":       []byte("%PDF-1.7 esto no es una imagen"),
		"vacío":                          nil,
	}
	for name, data := range cases {
		if _, ok := ReadQR(data); ok {
			t.Errorf("%s: no debía reconocerse como factura electrónica", name)
		}
	}
}

// El aumento se midió con fotos reales (ver zooms); acá se cuida que agrandar no deforme la imagen.
func TestEnlargeScalesAndInterpolatesBetweenPixels(t *testing.T) {
	src := image.NewGray(image.Rect(0, 0, 2, 1))
	src.Pix = []uint8{0, 200}

	got := enlarge(src, 2)

	want := []uint8{0, 100, 200, 200, 0, 100, 200, 200}
	if got.Bounds().Dx() != 4 || got.Bounds().Dy() != 2 || !bytes.Equal(got.Pix, want) {
		t.Errorf("enlarge = %dx%d %v, se esperaba 4x2 %v", got.Bounds().Dx(), got.Bounds().Dy(), got.Pix, want)
	}
	if enlarge(src, 1) != src {
		t.Error("con aumento 1 no hace falta copiar la imagen")
	}
}
