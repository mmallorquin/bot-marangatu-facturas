package benchmark

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mmallorquin/bot-marangatu-facturas/internal/invoice"
)

const fixturesDir = "../../tests/fixtures"

func TestScoreCountsPhotosWithEveryExpectedFieldRight(t *testing.T) {
	// Arrange: la primera foto se lee bien (con otro formato de nombre y número); la segunda trae mal el RUC.
	expected := Expected{"a.png": validInvoice(110_000), "b.png": validInvoice(220_000)}
	sameWithNoise := validInvoice(110_000)
	sameWithNoise.IssuerName = "  comercial   EJEMPLO "
	sameWithNoise.Number = "1-1-1234"
	wrongRUC := validInvoice(220_000)
	wrongRUC.IssuerRUC = "80000519-1"
	runs := []Run{run("a.png", gemini, sameWithNoise, 0, 1), run("b.png", gemini, wrongRUC, 0, 1)}

	// Act
	scores := Score(runs, expected)

	// Assert
	got := scores[gemini]
	if got.Photos != 2 || got.Exact != 1 {
		t.Fatalf("fotos = %d, exactas = %d; se esperaba 2 y 1", got.Photos, got.Exact)
	}
	if got.Wrong[invoice.FieldIssuerRUC] != 1 || len(got.Wrong) != 1 || len(got.Empty) != 0 {
		t.Errorf("fallos por campo = %v, vacíos = %v", got.Wrong, got.Empty)
	}
}

func TestScoreTellsAnEmptyFieldFromAWrongOne(t *testing.T) {
	// Un campo que no se lee debe volver vacío y dudoso: no acierta, pero tampoco inventa.
	expected := Expected{"a.png": validInvoice(110_000)}
	unread := validInvoice(110_000)
	unread.Timbrado = ""
	unread.UncertainFields = []string{invoice.FieldTimbrado}

	got := Score([]Run{run("a.png", gemini, unread, 0, 1)}, expected)[gemini]

	if got.Exact != 0 || got.Empty[invoice.FieldTimbrado] != 1 || len(got.Wrong) != 0 {
		t.Errorf("exactas = %d, vacíos = %v, mal = %v", got.Exact, got.Empty, got.Wrong)
	}
}

func TestScoreAcceptsNoInventedDataForSomethingThatIsNotAnInvoice(t *testing.T) {
	expected := Expected{"lista.png": {IsInvoice: false}, "borrosa.png": {IsInvoice: false}, "otra.png": {IsInvoice: false}}
	blank := invoice.Invoice{IsInvoice: true, UncertainFields: []string{invoice.FieldIssuerRUC}} // dice factura, pero no inventa nada
	runs := []Run{
		run("lista.png", gemini, invoice.Invoice{}, 0, 1),
		run("borrosa.png", gemini, blank, 0, 1),
		run("otra.png", gemini, validInvoice(110_000), 0, 1), // inventó una factura entera
	}

	got := Score(runs, expected)[gemini]

	if got.Photos != 3 || got.Exact != 2 || got.Wrong[invoice.FieldIsInvoice] != 1 {
		t.Errorf("fotos = %d, exactas = %d, mal = %v", got.Photos, got.Exact, got.Wrong)
	}
}

func TestScoreCountsAReadErrorAsAMissAndSkipsPhotosWithoutExpectedValues(t *testing.T) {
	expected := Expected{"a.png": validInvoice(110_000)}
	failed := Run{Photo: "a.png", Setup: gemini, Err: os.ErrDeadlineExceeded}
	runs := []Run{failed, run("sin-esperado.png", gemini, validInvoice(1), 0, 1)}

	got := Score(runs, expected)[gemini]

	if got.Photos != 1 || got.Exact != 0 {
		t.Errorf("fotos = %d, exactas = %d: un error de lectura no acierta y una foto sin esperado no cuenta", got.Photos, got.Exact)
	}
}

func TestLoadExpectedIsOptional(t *testing.T) {
	expected, err := LoadExpected(t.TempDir())
	if err != nil || expected != nil {
		t.Errorf("sin esperado.json no hay comparación ni error: %v, %v", expected, err)
	}
}

func TestLoadExpectedRejectsABrokenFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ExpectedFile), []byte("{no es json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadExpected(dir); err == nil {
		t.Error("un esperado.json roto debe avisar, no ignorarse")
	}
}

func TestFormatTablesAddsAccuracyOnlyWhenThereAreExpectedValues(t *testing.T) {
	wrongRUC := validInvoice(110_000)
	wrongRUC.IssuerRUC = "80000519-1"
	runs := []Run{run("a.png", gemini, wrongRUC, 0, 1)}
	summaries := Summarize(runs)

	plain := FormatTables(summaries, runs, nil)
	scored := FormatTables(summaries, runs, Score(runs, Expected{"a.png": validInvoice(110_000)}))

	if strings.Contains(plain, "esperado") {
		t.Errorf("sin valores esperados no hay tabla de aciertos:\n%s", plain)
	}
	for _, want := range []string{"## Contra esperado.json", "| 0 de 1 |", "RUC"} {
		if !strings.Contains(scored, want) {
			t.Errorf("falta %q en:\n%s", want, scored)
		}
	}
	if strings.Contains(scored, "80000519") {
		t.Errorf("la tabla no debe mostrar datos de las facturas:\n%s", scored)
	}
}

// Los fixtures del repo son comprobantes ficticios: este test cuida que cada imagen tenga su
// valor esperado, que no sobre ninguno y que los valores esperados sean facturas coherentes.
func TestRepoFixturesMatchTheirExpectedValues(t *testing.T) {
	photos, err := LoadPhotos(fixturesDir)
	if err != nil {
		t.Fatal(err)
	}
	expected, err := LoadExpected(fixturesDir)
	if err != nil || expected == nil {
		t.Fatalf("no se pudo leer %s: %v", ExpectedFile, err)
	}
	if len(photos) < 10 || len(photos) != len(expected) {
		t.Fatalf("fotos = %d, valores esperados = %d: se esperaban al menos 10 y la misma cantidad", len(photos), len(expected))
	}
	invoices, others := 0, 0
	for _, photo := range photos {
		want, ok := expected[photo.Name]
		if !ok {
			t.Errorf("%s no tiene valores esperados", photo.Name)
			continue
		}
		if !want.IsInvoice {
			others++
			continue
		}
		invoices++
		if issues := invoice.Validate(want); len(issues) != 0 {
			t.Errorf("%s: los valores esperados no son una factura coherente: %+v", photo.Name, issues)
		}
	}
	if invoices == 0 || others == 0 {
		t.Errorf("los fixtures deben incluir facturas (%d) y casos que no lo son (%d)", invoices, others)
	}
}
