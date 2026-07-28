package catalogpdf

import (
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"dalibra-api/internal/modules/clothing/domain"

	"codeberg.org/go-pdf/fpdf"
)

const (
	pageWidth  = 210.0
	pageHeight = 297.0
)

//go:embed assets/logo.png
var coverLogo []byte

type Generator struct {
	uploadDirectory string
}

func New(uploadDirectory string) *Generator {
	return &Generator{uploadDirectory: uploadDirectory}
}

func (g *Generator) Generate(destination io.Writer, items []domain.Clothing) error {
	pdf := fpdf.New("P", "mm", "A4", "")
	translate := pdf.UnicodeTranslatorFromDescriptor("")
	pdf.SetMargins(16, 16, 16)
	pdf.SetAutoPageBreak(false, 14)
	pdf.SetTitle(translate("Catálogo Dalibra"), false)
	pdf.SetAuthor("Dalibra", false)
	pdf.SetCreator("Dalibra API", false)
	pdf.SetFooterFunc(func() {
		pdf.SetY(-11)
		pdf.SetFont("Helvetica", "", 7)
		if pdf.PageNo() == 1 {
			pdf.SetTextColor(26, 42, 68)
		} else {
			pdf.SetTextColor(107, 114, 128)
		}
		pdf.CellFormat(0, 4, fmt.Sprintf("DALIBRA - %02d", pdf.PageNo()), "", 0, "C", false, 0, "")
	})

	addCatalogPage := func(showIntroduction bool) {
		pdf.AddPage()
		pdf.SetFillColor(242, 238, 230)
		pdf.Rect(0, 0, pageWidth, pageHeight, "F")
		pdf.SetTextColor(26, 42, 68)
		pdf.SetFont("Helvetica", "B", 17)
		pdf.SetXY(16, 13)
		pdf.CellFormat(0, 8, "D A L I B R A", "", 1, "L", false, 0, "")
		pdf.SetDrawColor(26, 42, 68)
		pdf.SetLineWidth(0.35)
		pdf.Line(16, 26, 194, 26)
		if showIntroduction {
			pdf.SetFont("Times", "", 34)
			pdf.SetXY(16, 33)
			pdf.CellFormat(0, 13, translate("Catálogo de prendas"), "", 1, "L", false, 0, "")
			pdf.SetFont("Helvetica", "", 9)
			pdf.SetTextColor(107, 114, 128)
			pdf.SetXY(16, 48)
			pdf.CellFormat(
				0,
				6,
				translate(fmt.Sprintf("Piezas disponibles · Actualizado el %s", time.Now().Format("02/01/2006"))),
				"",
				1,
				"L",
				false,
				0,
				"",
			)
		}
	}

	g.drawCover(pdf, translate, len(items))
	addCatalogPage(true)

	if len(items) == 0 {
		pdf.SetTextColor(26, 42, 68)
		pdf.SetFont("Times", "", 22)
		pdf.SetXY(16, 90)
		pdf.CellFormat(0, 10, translate("Muy pronto habrá nuevas prendas."), "", 1, "C", false, 0, "")
		return pdf.Output(destination)
	}

	y := 61.0
	for index, item := range items {
		if y+66 > 282 {
			addCatalogPage(false)
			y = 34
		}
		g.drawItem(pdf, translate, item, index+1, y)
		y += 70
	}

	return pdf.Output(destination)
}

func (g *Generator) drawCover(
	pdf *fpdf.Fpdf,
	translate func(string) string,
	itemCount int,
) {
	pdf.AddPage()
	pdf.SetFillColor(242, 238, 230)
	pdf.Rect(0, 0, pageWidth, pageHeight, "F")

	logoOptions := fpdf.ImageOptions{ImageType: "PNG", ReadDpi: true}
	pdf.RegisterImageOptionsReader(
		"dalibra-cover-logo",
		logoOptions,
		bytes.NewReader(coverLogo),
	)
	pdf.ImageOptions(
		"dalibra-cover-logo",
		62,
		24,
		22,
		22,
		false,
		logoOptions,
		0,
		"",
	)

	pdf.SetTextColor(26, 42, 68)
	pdf.SetFont("Helvetica", "B", 18)
	pdf.SetXY(89, 30)
	pdf.CellFormat(70, 9, "D A L I B R A", "", 1, "L", false, 0, "")

	pdf.SetDrawColor(26, 42, 68)
	pdf.SetLineWidth(0.3)
	pdf.Line(55, 61, 155, 61)

	pdf.SetFont("Helvetica", "B", 9)
	pdf.SetXY(0, 82)
	pdf.CellFormat(pageWidth, 6, translate("CATÁLOGO DE PRENDAS"), "", 1, "C", false, 0, "")

	pdf.SetFont("Times", "", 45)
	pdf.SetXY(25, 104)
	pdf.MultiCell(160, 18, translate("Prendas con\npersonalidad."), "", "C", false)

	pdf.SetFont("Helvetica", "", 10)
	pdf.SetTextColor(107, 114, 128)
	pdf.SetXY(42, 160)
	pdf.MultiCell(
		126,
		6,
		translate("Una selección de piezas para vestir a tu manera, con los detalles esenciales de cada prenda."),
		"",
		"C",
		false,
	)

	pdf.SetDrawColor(188, 184, 176)
	pdf.Line(72, 200, 138, 200)

	pdf.SetFont("Helvetica", "", 8)
	pdf.SetTextColor(107, 114, 128)
	pdf.SetXY(0, 210)
	pdf.CellFormat(
		pageWidth,
		5,
		translate(fmt.Sprintf("EDICIÓN 2026  ·  %d %s", itemCount, itemLabel(itemCount))),
		"",
		1,
		"C",
		false,
		0,
		"",
	)
	pdf.SetXY(0, 219)
	pdf.CellFormat(
		pageWidth,
		5,
		translate(fmt.Sprintf("ACTUALIZADO EL %s", time.Now().Format("02/01/2006"))),
		"",
		1,
		"C",
		false,
		0,
		"",
	)
}

func itemLabel(count int) string {
	if count == 1 {
		return "PRENDA"
	}
	return "PRENDAS"
}

func (g *Generator) drawItem(
	pdf *fpdf.Fpdf,
	translate func(string) string,
	item domain.Clothing,
	number int,
	y float64,
) {
	const (
		x          = 16.0
		cardWidth  = 178.0
		cardHeight = 64.0
		imageWidth = 45.0
	)

	pdf.SetFillColor(250, 248, 243)
	pdf.SetDrawColor(214, 209, 200)
	pdf.Rect(x, y, cardWidth, cardHeight, "DF")

	imageDrawn := false
	if len(item.Images) > 0 {
		if path, ok := g.localImagePath(item.Images[0].URL); ok {
			pdf.ImageOptions(
				path,
				x,
				y,
				imageWidth,
				cardHeight,
				false,
				fpdf.ImageOptions{ReadDpi: true},
				0,
				"",
			)
			imageDrawn = true
		}
	}
	if !imageDrawn {
		pdf.SetFillColor(230, 224, 214)
		pdf.Rect(x, y, imageWidth, cardHeight, "F")
		pdf.SetTextColor(107, 114, 128)
		pdf.SetFont("Helvetica", "B", 7)
		pdf.SetXY(x, y+29)
		pdf.CellFormat(imageWidth, 5, "DALIBRA", "", 0, "C", false, 0, "")
	}

	contentX := x + imageWidth + 7
	contentWidth := cardWidth - imageWidth - 14
	pdf.SetTextColor(107, 114, 128)
	pdf.SetFont("Helvetica", "B", 7)
	pdf.SetXY(contentX, y+6)
	pdf.CellFormat(
		contentWidth,
		4,
		translate(fmt.Sprintf("%02d  ·  %s  ·  %s", number, item.Category.Name, item.Status.Name)),
		"",
		1,
		"L",
		false,
		0,
		"",
	)

	pdf.SetTextColor(26, 42, 68)
	pdf.SetFont("Times", "", 20)
	pdf.SetXY(contentX, y+13)
	pdf.CellFormat(contentWidth, 9, translate(item.Name), "", 1, "L", false, 0, "")

	pdf.SetFont("Helvetica", "B", 10)
	pdf.SetXY(contentX, y+25)
	pdf.CellFormat(
		contentWidth,
		5,
		translate(fmt.Sprintf("$%.0f %s", float64(item.PriceCents)/100, item.Currency)),
		"",
		1,
		"L",
		false,
		0,
		"",
	)

	pdf.SetTextColor(107, 114, 128)
	pdf.SetFont("Helvetica", "", 8)
	pdf.SetXY(contentX, y+34)
	pdf.MultiCell(contentWidth, 4.3, translate(item.Summary), "", "L", false)

	pdf.SetTextColor(26, 42, 68)
	pdf.SetFont("Helvetica", "", 7)
	pdf.SetXY(contentX, y+55)
	pdf.CellFormat(
		contentWidth,
		4,
		translate(fmt.Sprintf("%s  ·  Talla %s", item.Audience, item.Size.Name)),
		"",
		0,
		"L",
		false,
		0,
		"",
	)
}

func (g *Generator) localImagePath(url string) (string, bool) {
	const uploadPrefix = "/uploads/"
	if !strings.HasPrefix(url, uploadPrefix) {
		return "", false
	}
	relativePath := filepath.Clean(strings.TrimPrefix(url, uploadPrefix))
	if relativePath == "." || strings.HasPrefix(relativePath, "..") {
		return "", false
	}
	switch strings.ToLower(filepath.Ext(relativePath)) {
	case ".jpg", ".jpeg", ".png", ".gif":
	default:
		return "", false
	}
	path := filepath.Join(g.uploadDirectory, relativePath)
	if _, err := os.Stat(path); err != nil {
		return "", false
	}
	return path, true
}
