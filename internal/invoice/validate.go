package invoice

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Nombres de campo usados en los problemas de validación (coinciden con el JSON).
const (
	FieldIsInvoice = "es_comprobante"
	FieldType      = "tipo"
	FieldIssuerRUC = "ruc_emisor"
	FieldTimbrado  = "timbrado"
	FieldNumber    = "numero"
	FieldDate      = "fecha"
	FieldCondition = "condicion"
	FieldCurrency  = "moneda"
	FieldExempt    = "exentas"
	FieldTaxed5    = "gravada_5"
	FieldTaxed10   = "gravada_10"
	FieldVAT5      = "iva_5"
	FieldVAT10     = "iva_10"
	FieldTotal     = "total"
	FieldCDC       = "cdc"
)

const (
	dateLayout = "2006-01-02"

	// En Paraguay los montos gravados incluyen IVA: IVA 10 % = gravada/11, IVA 5 % = gravada/21.
	vat10Divisor = 11
	vat5Divisor  = 21

	// Tolerancia por redondeos: 1 % del IVA esperado, y nunca menos de vatMinToleranceGs.
	vatTolerancePercent = 1
	vatMinToleranceGs   = 2

	// La suma de columnas puede diferir del total en 1 Gs por redondeo.
	totalToleranceGs = 1
)

var (
	timbradoPattern = regexp.MustCompile(`^\d{8}$`)
	numberPattern   = regexp.MustCompile(`^\d{3}-\d{3}-\d{7}$`)
	cdcPattern      = regexp.MustCompile(`^\d{44}$`)
)

// Issue es un dato que no pasó la validación.
type Issue struct {
	Field   string
	Message string
}

// Clean indica que la factura se puede guardar sin mirarla: sin problemas de validación,
// sin avisos y sin campos dudosos.
func Clean(inv Invoice) bool {
	return inv.IsInvoice && len(Validate(inv)) == 0 && len(Warnings(inv)) == 0 && len(inv.UncertainFields) == 0
}

// Warnings son datos que conviene revisar pero que no impiden guardar.
func Warnings(inv Invoice) []Issue {
	var warnings []Issue
	if inv.Type == TypeOther {
		warnings = append(warnings, Issue{FieldType, "no reconocí el tipo de comprobante y así no entra al archivo: si es una factura o un ticket, corregí el tipo"})
	}
	if inv.CDC == "" {
		return warnings
	}
	cdc, err := ParseCDC(inv.CDC)
	if err != nil {
		return warnings // CDC incompleto: lo informa Validate, porque decide si la factura entra al archivo
	}
	if !cdc.CheckDigitOK() {
		warnings = append(warnings, Issue{FieldCDC, "el dígito verificador del CDC no cierra: revisá que esté bien copiado"})
	}
	// El CDC trae el RUC, el número y la fecha: si no coinciden con la lectura, alguno de los dos está mal.
	if ruc := strings.ToUpper(strings.TrimSpace(inv.IssuerRUC)); ruc != "" && ruc != cdc.RUC() {
		warnings = append(warnings, Issue{FieldIssuerRUC, fmt.Sprintf("según el CDC el RUC es %s, pero la lectura dice %s", cdc.RUC(), inv.IssuerRUC)})
	}
	if number := NormalizeNumber(inv.Number); number != "" && number != cdc.Number() {
		warnings = append(warnings, Issue{FieldNumber, fmt.Sprintf("según el CDC el número es %s, pero la lectura dice %s", cdc.Number(), inv.Number)})
	}
	if inv.Date != "" && inv.Date != cdc.Date {
		warnings = append(warnings, Issue{FieldDate, fmt.Sprintf("según el CDC la fecha es %s, pero la lectura dice %s", cdc.Date, inv.Date)})
	}
	return warnings
}

// Validate revisa que la factura sea coherente. No modifica la factura recibida.
// Devuelve una lista vacía si todo está bien.
func Validate(inv Invoice) []Issue {
	if !inv.IsInvoice {
		return []Issue{{FieldIsInvoice, "la imagen no parece ser una factura"}}
	}

	var issues []Issue
	issues = append(issues, validateIdentity(inv)...)
	issues = append(issues, validateAmounts(inv)...)
	issues = append(issues, validateCDC(inv)...)
	return issues
}

func validateIdentity(inv Invoice) []Issue {
	var issues []Issue
	if strings.TrimSpace(inv.IssuerName) == "" {
		issues = append(issues, Issue{FieldIssuerName, "falta la razón social del emisor"})
	}
	if err := ValidateRUC(inv.IssuerRUC); err != nil {
		issues = append(issues, Issue{FieldIssuerRUC, err.Error()})
	}
	if !timbradoPattern.MatchString(inv.Timbrado) {
		issues = append(issues, Issue{FieldTimbrado, "el timbrado debe tener 8 dígitos"})
	}
	if !numberPattern.MatchString(inv.Number) {
		issues = append(issues, Issue{FieldNumber, "el número debe tener el formato 001-001-0000001"})
	}
	if _, err := time.Parse(dateLayout, inv.Date); err != nil {
		issues = append(issues, Issue{FieldDate, "la fecha no es válida"})
	}
	if inv.Condition != ConditionCash && inv.Condition != ConditionCredit {
		issues = append(issues, Issue{FieldCondition, "la condición debe ser contado o crédito"})
	}
	if inv.Currency != CurrencyPYG {
		issues = append(issues, Issue{FieldCurrency, "por ahora solo se soportan facturas en guaraníes"})
	}
	return issues
}

// validateCDC exige resolver un CDC que no se leyó bien. El CDC decide si la factura es electrónica
// y por lo tanto si entra al archivo: vacío por ilegible entraría como factura en papel, e incompleto
// dejaría afuera una factura en papel. Se resuelve escribiéndolo o indicando que no tiene.
func validateCDC(inv Invoice) []Issue {
	switch {
	case inv.CDC == "" && slices.Contains(inv.UncertainFields, FieldCDC):
		return []Issue{{FieldCDC, "no pude leer el CDC. Si el comprobante trae un código QR es electrónico: ya figura en Marangatu y podés descartarlo. Si no, indicá que no tiene CDC"}}
	case inv.CDC != "" && !cdcPattern.MatchString(inv.CDC):
		return []Issue{{FieldCDC, "el CDC debería tener 44 dígitos; corregilo o quitalo si la factura no es electrónica"}}
	}
	return nil
}

func validateAmounts(inv Invoice) []Issue {
	var issues []Issue
	amounts := []struct {
		field string
		value int64
	}{
		{FieldExempt, inv.Exempt}, {FieldTaxed5, inv.Taxed5}, {FieldTaxed10, inv.Taxed10},
		{FieldVAT5, inv.VAT5}, {FieldVAT10, inv.VAT10}, {FieldTotal, inv.Total},
	}
	for _, a := range amounts {
		if a.value < 0 {
			issues = append(issues, Issue{a.field, "el monto no puede ser negativo"})
		}
	}

	if inv.Total <= 0 {
		issues = append(issues, Issue{FieldTotal, "falta el total del comprobante"})
	}
	sum := inv.Exempt + inv.Taxed5 + inv.Taxed10
	if inv.Type == TypeTicket && sum == 0 && inv.VAT5 == 0 && inv.VAT10 == 0 {
		return issues // un ticket puede traer solo el total; el archivo no lleva su desglose
	}
	if abs(sum-inv.Total) > totalToleranceGs {
		issues = append(issues, Issue{FieldTotal,
			fmt.Sprintf("exentas + gravadas suman %d, pero el total dice %d", sum, inv.Total)})
	}
	if issue, ok := checkVAT(FieldVAT10, inv.Taxed10, inv.VAT10, vat10Divisor); !ok {
		issues = append(issues, issue)
	}
	if issue, ok := checkVAT(FieldVAT5, inv.Taxed5, inv.VAT5, vat5Divisor); !ok {
		issues = append(issues, issue)
	}
	return issues
}

func checkVAT(field string, taxed, vat, divisor int64) (Issue, bool) {
	expected := roundDiv(taxed, divisor)
	tolerance := max(expected*vatTolerancePercent/100, vatMinToleranceGs)
	if abs(vat-expected) <= tolerance {
		return Issue{}, true
	}
	return Issue{field, fmt.Sprintf("el IVA debería ser cerca de %s, pero dice %s", thousands(expected), thousands(vat))}, false
}

// thousands escribe un monto con punto de miles, como en las facturas: 13636 → "13.636".
func thousands(n int64) string {
	digits := strconv.FormatInt(abs(n), 10)
	var b strings.Builder
	if n < 0 {
		b.WriteByte('-')
	}
	for i, d := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(d)
	}
	return b.String()
}

// roundDiv divide redondeando al entero más cercano (para montos no negativos).
func roundDiv(n, d int64) int64 {
	return (n + d/2) / d
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}
