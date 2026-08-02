package rendering

import (
	"context"
	"encoding/json"
	"fmt"
	"invoice-manager/internal/invoice"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type RenderDTO struct {
	Number        string       `json:"number"`
	IssueDate     string       `json:"issue_date"`
	DueDate       string       `json:"due_date"`
	ClientName    string       `json:"client_name"`
	ClientAddress string       `json:"client_address"`
	ClientTaxID   string       `json:"client_tax_id"`
	Items         []RenderItem  `json:"items"`
	Subtotal      int64        `json:"subtotal"`
	TaxRate       float64      `json:"tax_rate"`
	TaxAmount     int64        `json:"tax_amount"`
	TotalAmount   int64        `json:"total_amount"`
}

type RenderItem struct {
	Description string  `json:"description"`
	Quantity    float64 `json:"quantity"`
	Rate        int64   `json:"rate"`
	Total       int64   `json:"total"`
}

type Renderer struct {
	outputDir string
}

func NewRenderer(outputDir string) *Renderer {
	return &Renderer{outputDir: outputDir}
}

func (r *Renderer) RenderPDF(inv *invoice.Invoice, clientName, clientAddress, clientTaxID string) (string, error) {
	// 1. Create a Rendering DTO
	dto := RenderDTO{
		Number:        inv.Number,
		IssueDate:     inv.IssueDate.Format("2006-01-02"),
		DueDate:       inv.DueDate.Format("2006-01-02"),
		ClientName:    clientName,
		ClientAddress: clientAddress,
		ClientTaxID:   clientTaxID,
		Subtotal:      int64(inv.Subtotal),
		TaxRate:       inv.TaxRate,
		TaxAmount:     int64(inv.TaxAmount),
		TotalAmount:   int64(inv.TotalAmount),
	}

	for _, item := range inv.Items {
		dto.Items = append(dto.Items, RenderItem{
			Description: item.Description,
			Quantity:    item.Quantity,
			Rate:        int64(item.Rate),
			Total:       int64(item.Total),
		})
	}

	// 2. Setup unique temporary directory
	tempDir, err := os.MkdirTemp("", "inv-render-")
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tempDir)

	// 3. Create frozen snapshot
	snapshot, err := json.MarshalIndent(dto, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal DTO: %w", err)
	}

	snapshotPath := filepath.Join(tempDir, "snapshot.json")
	if err := os.WriteFile(snapshotPath, snapshot, 0600); err != nil {
		return "", fmt.Errorf("failed to write snapshot: %w", err)
	}

	// 4. Render with LuaLaTeX
	jobName := fmt.Sprintf("inv_%s", inv.ID)
	pdfPath := filepath.Join(r.outputDir, fmt.Sprintf("%s.pdf", inv.Number))

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// We must copy template.tex to the tempDir because snapshot.json is there
	templatePath := "internal/rendering/template.tex"
	content, err := os.ReadFile(templatePath)
	if err != nil {
		return "", fmt.Errorf("failed to read template: %w", err)
	}
	if err := os.WriteFile(filepath.Join(tempDir, "template.tex"), content, 0644); err != nil {
		return "", fmt.Errorf("failed to write template to temp dir: %w", err)
	}

	cmd := exec.CommandContext(ctx, "lualatex",
		"-interaction=nonstopmode",
		"-output-directory="+tempDir,
		"-jobname="+jobName,
		"template.tex",
	)
	cmd.Dir = tempDir

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("lualatex error: %w", err)
	}

	// Move the resulting PDF from tempDir to outputDir
	generatedPdf := filepath.Join(tempDir, jobName+".pdf")
	inputData, err := os.ReadFile(generatedPdf)
	if err != nil {
		return "", fmt.Errorf("failed to read generated pdf: %w", err)
	}
	if err := os.WriteFile(pdfPath, inputData, 0644); err != nil {
		return "", fmt.Errorf("failed to save pdf to output dir: %w", err)
	}

	return pdfPath, nil
}
