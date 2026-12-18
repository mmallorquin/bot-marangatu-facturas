package openrouter

import (
	"slices"
	"strings"
	"testing"

	"github.com/mmallorquin/bot-marangatu-facturas/internal/invoice"
)

// El proveedor puede devolver un valor válido y a la vez marcarlo como dudoso.
func TestOCRReviewContract(t *testing.T) {
	for _, field := range []string{"", invoice.FieldIssuerRUC, invoice.FieldDate, invoice.FieldNumber, invoice.FieldTotal} {
		name := field
		if name == "" {
			name = "sin_dudas"
		}
		t.Run(name, func(t *testing.T) {
			payload := invoiceJSON
			if field != "" {
				payload = strings.Replace(payload, `"campos_dudosos":[]`, `"campos_dudosos":["`+field+`"]`, 1)
			}
			result, err := parseResult([]byte(fakeChatResponse(payload, "stop")))
			if err != nil {
				t.Fatal(err)
			}
			inv := result.Invoice
			if inv.IssuerRUC != "80000519-8" || inv.Date != "2026-09-20" || inv.Number != "001-001-0001234" || inv.Total != 150000 {
				t.Fatal("se alteró un campo fiscal al decodificar")
			}
			if field != "" && !slices.Equal(inv.UncertainFields, []string{field}) {
				t.Fatalf("no se conservó la duda sobre %s", field)
			}
			if invoice.Clean(inv) != (field == "") {
				t.Fatal("clasificación de revisión incorrecta")
			}
		})
	}
}
