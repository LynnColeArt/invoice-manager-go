package main

import (
	"fmt"
	"invoice-manager/internal/audit"
	"invoice-manager/internal/auth"
	"invoice-manager/internal/client"
	"invoice-manager/internal/httpapi"
	"invoice-manager/internal/invoice"
	"invoice-manager/internal/payment"
	"invoice-manager/internal/project"
	"invoice-manager/internal/rendering"
	"invoice-manager/internal/schedule"
	"invoice-manager/internal/reporting"
	"invoice-manager/internal/storage"
	"invoice-manager/internal/storage/sqlite"
	"net/http"
	"os"
	"time"
)

func main() {
	fmt.Println("Invoice Manager Server starting on :8080...")

	// 1. Database Initialization
	db, err := storage.OpenSQLite("invoice_manager.db")
	if err != nil {
		panic(fmt.Sprintf("failed to open database: %v", err))
	}
	defer db.Close()

	// 2. Run Schema
	schema, err := os.ReadFile("internal/storage/schema.sql")
	if err != nil {
		panic(fmt.Sprintf("failed to read schema: %v", err))
	}
	if _, err := db.Exec(string(schema)); err != nil {
		panic(fmt.Sprintf("failed to apply schema: %v", err))
	}

	// 3. Output dir for PDFs
	outputDir := "render_output"
	os.MkdirAll(outputDir, 0755)

	// 4. Initialize Repositories (SQLite)
	clientRepo := sqlite.NewClientRepo(db)
	projectRepo := sqlite.NewProjectRepo(db)
	invoiceRepo := sqlite.NewInvoiceRepo(db)
	paymentRepo := sqlite.NewPaymentRepo(db)
	scheduleRepo := sqlite.NewScheduleRepo(db)
	auditRepo := sqlite.NewAuditRepo(db)

	// 5. Initialize Auth
			apiKey := os.Getenv("API_KEY")
		if apiKey == "" {
			fmt.Println("API_KEY environment variable not set, using default 'test-api-key'")
			apiKey = "test-api-key"
		}
		authSvc := auth.NewManager(apiKey)

	// 6. Initialize Services
	auditSvc := audit.NewService(auditRepo)
	clientSvc := client.NewService(clientRepo)
	projectSvc := project.NewService(projectRepo)

	// The invoice service now needs the payment repo to calculate totals
	invoiceSvc := invoice.NewService(invoiceRepo, auditSvc, paymentRepo)
	paymentSvc := payment.NewService(paymentRepo, invoiceSvc, auditSvc)
	scheduleSvc := schedule.NewService(scheduleRepo, invoiceSvc)
	reportingSvc := reporting.NewService(invoiceRepo)
	renderer := rendering.NewRenderer(outputDir)

	// Start scheduling worker
	go func() {
		for {
			fmt.Println("Running schedule processor...")
			if err := scheduleSvc.ProcessSchedules(); err != nil {
				fmt.Printf("Schedule error: %v\n", err)
			}
			time.Sleep(1 * time.Minute)
		}
	}()

	// Initialize server
	srv := httpapi.NewServer(clientSvc, projectSvc, invoiceSvc, paymentSvc, renderer, reportingSvc, authSvc)

	if err := http.ListenAndServe(":8080", srv.Handler()); err != nil {
		panic(err)
	}
}
