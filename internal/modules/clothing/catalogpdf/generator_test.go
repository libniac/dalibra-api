package catalogpdf

import (
	"bytes"
	"strings"
	"testing"

	"dalibra-api/internal/modules/clothing/domain"
)

func TestGenerateCreatesPDF(t *testing.T) {
	var output bytes.Buffer
	generator := New(t.TempDir())
	items := []domain.Clothing{{
		ID:         1,
		Name:       "Camisa marfil",
		Summary:    "Una pieza versátil para todos los días.",
		Category:   domain.Category{Name: "Camisas"},
		Status:     domain.Status{Name: "Disponible"},
		Size:       domain.Size{Name: "M"},
		Audience:   "Mujer",
		PriceCents: 34900,
		Currency:   "MXN",
	}}

	if err := generator.Generate(&output, items); err != nil {
		t.Fatalf("Generate() returned error: %v", err)
	}
	if !strings.HasPrefix(output.String(), "%PDF-") {
		t.Fatal("Generate() output is not a PDF document")
	}
	if output.Len() < 1000 {
		t.Fatalf("Generate() output length = %d, want a non-empty catalog", output.Len())
	}
}
