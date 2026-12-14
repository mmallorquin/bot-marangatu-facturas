package benchmark

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/mmallorquin/bot-marangatu-facturas/internal/invoice"
)

// ExpectedFile es el archivo opcional, junto a las fotos, con los valores correctos de cada una:
// un objeto JSON cuya clave es el nombre del archivo y cuyo valor usa los mismos campos que
// devuelve el modelo. Con él, comparar mide aciertos reales y no solo acuerdo entre modelos.
const ExpectedFile = "esperado.json"

// Expected son los valores correctos de cada foto, por nombre de archivo.
type Expected map[string]invoice.Invoice

// LoadExpected lee ExpectedFile de dir. Si no existe devuelve nil: la comparación es opcional.
func LoadExpected(dir string) (Expected, error) {
	data, err := os.ReadFile(filepath.Join(dir, ExpectedFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("leyendo %s: %w", ExpectedFile, err)
	}
	var expected Expected
	if err := json.Unmarshal(data, &expected); err != nil {
		return nil, fmt.Errorf("%s no es un JSON válido: %w", ExpectedFile, err)
	}
	return expected, nil
}

// comparedFields son los datos que se comparan contra el valor esperado, ya normalizados
// para que un espacio de más o un número sin ceros no cuente como error de lectura.
var comparedFields = []struct {
	name, label string
	value       func(invoice.Invoice) string
}{
	{invoice.FieldIssuerRUC, "RUC", func(i invoice.Invoice) string { return strings.ToUpper(strings.TrimSpace(i.IssuerRUC)) }},
	{invoice.FieldIssuerName, "razón social", func(i invoice.Invoice) string {
		return strings.ToUpper(strings.Join(strings.Fields(i.IssuerName), " "))
	}},
	{invoice.FieldTimbrado, "timbrado", func(i invoice.Invoice) string { return strings.TrimSpace(i.Timbrado) }},
	{invoice.FieldNumber, "número", func(i invoice.Invoice) string { return invoice.NormalizeNumber(i.Number) }},
	{invoice.FieldDate, "fecha", func(i invoice.Invoice) string { return i.Date }},
	{invoice.FieldTotal, "total", func(i invoice.Invoice) string { return amount(i.Total) }},
	{invoice.FieldVAT10, "IVA 10 %", func(i invoice.Invoice) string { return amount(i.VAT10) }},
	{invoice.FieldVAT5, "IVA 5 %", func(i invoice.Invoice) string { return amount(i.VAT5) }},
	{invoice.FieldExempt, "exentas", func(i invoice.Invoice) string { return amount(i.Exempt) }},
}

// isInvoiceLabel nombra el fallo de clasificar mal la imagen (factura o no).
const isInvoiceLabel = "es comprobante"

// amount deja el 0 como vacío: un monto que el modelo no leyó llega en 0.
func amount(n int64) string {
	if n == 0 {
		return ""
	}
	return strconv.FormatInt(n, 10)
}

// Accuracy son los aciertos de una configuración contra los valores esperados.
type Accuracy struct {
	Photos int            // fotos con valor esperado
	Exact  int            // fotos con todos los campos comparados correctos
	Wrong  map[string]int // por campo: se leyó un valor distinto del esperado
	Empty  map[string]int // por campo: vino vacío (no acierta, pero tampoco inventa)
}

// Score compara cada lectura con su valor esperado. Las fotos sin valor esperado no cuentan.
// Devuelve nil si no hay valores esperados.
func Score(runs []Run, expected Expected) map[Setup]Accuracy {
	if expected == nil {
		return nil
	}
	scores := map[Setup]Accuracy{}
	for _, r := range runs {
		want, ok := expected[r.Photo]
		if !ok {
			continue
		}
		acc, seen := scores[r.Setup]
		if !seen {
			acc = Accuracy{Wrong: map[string]int{}, Empty: map[string]int{}}
		}
		acc.Photos++
		if scoreRun(r, want, acc) {
			acc.Exact++
		}
		scores[r.Setup] = acc
	}
	return scores
}

// scoreRun anota en acc los campos que fallaron y devuelve si la lectura acertó todo.
func scoreRun(r Run, want invoice.Invoice, acc Accuracy) bool {
	if r.Err != nil {
		return false
	}
	got := r.Result.Invoice
	if !want.IsInvoice {
		// Algo que no es un comprobante, o que no se puede leer: lo correcto es no inventar datos.
		if invented(got) {
			acc.Wrong[invoice.FieldIsInvoice]++
			return false
		}
		return true
	}
	if !got.IsInvoice {
		acc.Wrong[invoice.FieldIsInvoice]++
		return false
	}
	exact := true
	for _, field := range comparedFields {
		read := field.value(got)
		switch {
		case read == field.value(want):
			continue
		case read == "":
			acc.Empty[field.name]++
		default:
			acc.Wrong[field.name]++
		}
		exact = false
	}
	return exact
}

// invented indica si la lectura trae algún dato de factura.
func invented(got invoice.Invoice) bool {
	if !got.IsInvoice {
		return false
	}
	for _, field := range comparedFields {
		if field.value(got) != "" {
			return true
		}
	}
	return false
}

// formatAccuracy arma la tabla de aciertos. Muestra nombres de campo y conteos, nunca valores.
func formatAccuracy(summaries []Summary, scores map[Setup]Accuracy) string {
	var b strings.Builder
	b.WriteString("\n## Contra " + ExpectedFile + "\n\n")
	b.WriteString("| Configuración | 🎯 Todos los campos bien | Campos mal leídos | Campos vacíos |\n|---|---|---|---|\n")
	for _, s := range summaries {
		acc := scores[s.Setup]
		fmt.Fprintf(&b, "| %s | %d de %d | %s | %s |\n", s.Setup.Label(), acc.Exact, acc.Photos, fieldCounts(acc.Wrong), fieldCounts(acc.Empty))
	}
	return b.String()
}

// fieldCounts lista "campo N" en el orden fijo de los campos comparados.
func fieldCounts(counts map[string]int) string {
	var parts []string
	if n := counts[invoice.FieldIsInvoice]; n > 0 {
		parts = append(parts, fmt.Sprintf("%s %d", isInvoiceLabel, n))
	}
	for _, field := range comparedFields {
		if n := counts[field.name]; n > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", field.label, n))
		}
	}
	if len(parts) == 0 {
		return "—"
	}
	return strings.Join(parts, ", ")
}
