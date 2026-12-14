package telegram

import (
	"bytes"
	"context"
	"image/png"
	"strings"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"

	"github.com/mmallorquin/bot-marangatu-facturas/internal/store"
)

// kudePhoto es la "foto" de una factura electrónica: el QR de su KuDE, con un CDC ficticio.
func kudePhoto(t *testing.T) []byte {
	t.Helper()
	url := "https://ekuatia.set.gov.py/consultas/qr?nVersion=150&Id=" + validCDC() + "&dTotGralOpe=150000"
	code, err := qrcode.NewQRCodeWriter().Encode(url, gozxing.BarcodeFormat_QR_CODE, 320, 320, nil)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := png.Encode(&out, code); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestElectronicInvoiceIsRecognizedByItsQRWithoutAPaidReadOrReview(t *testing.T) {
	// Arrange
	h := newHarness(t)
	h.telegram.fileBytes = kudePhoto(t)

	// Act
	h.sendPhoto()

	// Assert: ni lectura paga, ni borrador para revisar; una respuesta que dice qué es y por qué no se carga.
	if len(h.reader.received) != 0 {
		t.Errorf("lecturas pagas = %d: el QR ya dice que es electrónica", len(h.reader.received))
	}
	if drafts, _ := h.store.Drafts(context.Background(), testChatID); len(drafts) != 0 {
		t.Errorf("borradores = %d: una electrónica no se revisa ni se guarda", len(drafts))
	}
	reply := h.telegram.lastSent(t)
	for _, want := range []string{"electrónica", "001-001-0001234", "80000519-8", "20/09/2026", "150.000", "Marangatu"} {
		if !strings.Contains(reply.text, want) {
			t.Errorf("falta %q en la respuesta: %q", want, reply.text)
		}
	}
	if reply.markup != "" || !strings.Contains(reply.replyTo, `"message_id":77`) {
		t.Errorf("la respuesta cita la foto y no trae botones: %+v", reply)
	}
	if job := h.jobs(t, testChatID)[0]; job.State != store.JobDone || job.InvoiceID != 0 {
		t.Errorf("el archivo queda terminado, sin factura: %+v", job)
	}
}

func TestPaperInvoiceStillGoesToTheReader(t *testing.T) {
	h := newHarness(t) // la foto de prueba no tiene QR

	h.sendPhoto()

	if len(h.reader.received) != 1 {
		t.Errorf("lecturas = %d: una factura en papel se lee como siempre", len(h.reader.received))
	}
}

func TestBatchSummaryCountsElectronicInvoices(t *testing.T) {
	text := batchSummary(batchProgress{files: 5, saved: 2, electronic: 2, review: []int64{7}})

	for _, want := range []string{"5 archivos", "2 guardadas", "2 electrónicas", "1 para revisar"} {
		if !strings.Contains(text, want) {
			t.Errorf("falta %q en %q", want, text)
		}
	}
}

func TestStatusDoesNotCallAnElectronicInvoiceNotAnInvoice(t *testing.T) {
	h := newHarness(t)
	h.telegram.fileBytes = kudePhoto(t)
	h.sendPhoto()

	h.sendText("/estado")

	if got := h.telegram.lastSent(t).text; strings.Contains(got, "no era una factura") || !strings.Contains(got, "sin cargar") {
		t.Errorf("estado = %q", got)
	}
}
