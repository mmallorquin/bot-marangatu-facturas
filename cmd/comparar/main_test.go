package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/mmallorquin/bot-marangatu-facturas/internal/benchmark"
)

func TestParseSetupsCombinesModelsAndEfforts(t *testing.T) {
	// Act
	setups, err := parseSetups(" a/modelo , b/modelo ", "defecto, none")

	// Assert
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	want := []benchmark.Setup{
		{Model: "a/modelo", Effort: ""}, {Model: "a/modelo", Effort: "none"},
		{Model: "b/modelo", Effort: ""}, {Model: "b/modelo", Effort: "none"},
	}
	if !slices.Equal(setups, want) {
		t.Errorf("setups = %v, se esperaba %v", setups, want)
	}
}

func TestParseSetupsRejectsInvalidInput(t *testing.T) {
	cases := map[string][2]string{
		"sin modelos":           {"", "defecto"},
		"razonamiento inválido": {"a/modelo", "muchísimo"},
	}

	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := parseSetups(args[0], args[1]); err == nil {
				t.Error("se esperaba un error")
			}
		})
	}
}

func TestCheckMinimumFailsWhenAConfigurationReadsTooFewPhotosRight(t *testing.T) {
	good := benchmark.Setup{Model: "modelo-bueno"}
	bad := benchmark.Setup{Model: "modelo-flojo"}
	scores := map[benchmark.Setup]benchmark.Accuracy{good: {Photos: 10, Exact: 9}, bad: {Photos: 10, Exact: 7}}

	if err := checkMinimum(scores, []benchmark.Setup{good}, 9); err != nil {
		t.Errorf("9 de 10 con mínimo 9 debe pasar: %v", err)
	}
	err := checkMinimum(scores, []benchmark.Setup{good, bad}, 9)
	if err == nil || !strings.Contains(err.Error(), "modelo-flojo") || !strings.Contains(err.Error(), "7 de 10") {
		t.Errorf("debía fallar nombrando la configuración y sus aciertos: %v", err)
	}
	if err := checkMinimum(nil, []benchmark.Setup{good}, 9); err == nil {
		t.Error("pedir un mínimo sin esperado.json es un error, no un éxito silencioso")
	}
	if err := checkMinimum(nil, []benchmark.Setup{good}, 0); err != nil {
		t.Errorf("sin mínimo no se exige nada: %v", err)
	}
}
