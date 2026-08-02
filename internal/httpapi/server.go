package httpapi

import (
	"encoding/json"
	"invoice-manager/internal/auth"
	"invoice-manager/internal/client"
	"invoice-manager/internal/invoice"
	"invoice-manager/internal/payment"
	"invoice-manager/internal/project"
	"invoice-manager/internal/rendering"
	"invoice-manager/internal/reporting"
	"net/http"
)

type Server struct {
	router       *http.ServeMux
	clientSvc    *client.Service
	projectSvc   *project.Service
	invoiceSvc   *invoice.Service
	paymentSvc   *payment.Service
	renderer     *rendering.Renderer
	reportingSvc *reporting.Service
	authMgr      *auth.Manager
}

func NewServer(cs *client.Service, ps *project.Service, is *invoice.Service, payS *payment.Service, ren *rendering.Renderer, rs *reporting.Service, am *auth.Manager) *Server {
	mux := http.NewServeMux()
	s := &Server{
		router:       mux,
		clientSvc:    cs,
		projectSvc:   ps,
		invoiceSvc:   is,
		paymentSvc:   payS,
		renderer:     ren,
		reportingSvc: rs,
		authMgr:      am,
	}
	s.routes()
	return s
}

func (s *Server) routes() {
	s.router.HandleFunc("/health", s.handleHealth)
	s.router.HandleFunc("/clients", s.authMiddleware(s.handleClients))
	s.router.HandleFunc("/projects", s.authMiddleware(s.handleProjects))
	s.router.HandleFunc("/invoices", s.authMiddleware(s.handleInvoices))
	s.router.HandleFunc("/invoices/transition", s.authMiddleware(s.handleTransition))
	s.router.HandleFunc("/invoices/pdf", s.authMiddleware(s.handlePDF))
	s.router.HandleFunc("/payments", s.authMiddleware(s.handlePayments))
	s.router.HandleFunc("/reports/summary", s.authMiddleware(s.handleSummary))
}

func (s *Server) authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Limit request body size to 1MB
		r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)

		key := r.Header.Get("X-API-Key")
		if err := s.authMgr.Authenticate(key); err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func decodeJSON(r *http.Request, v interface{}) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(v)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (s *Server) handleClients(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		clients, err := s.clientSvc.ListClients()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(clients)
	case http.MethodPost:
		var req struct {
			Name    string `json:"name"`
			Email   string `json:"email"`
			Address string `json:"address"`
			TaxID   string `json:"tax_id"`
		}
		if err := decodeJSON(r, &req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		c, err := s.clientSvc.CreateClient(req.Name, req.Email, req.Address, req.TaxID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(c)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleProjects(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		clientID := r.URL.Query().Get("client_id")
		if clientID == "" {
			http.Error(w, "client_id query param is required", http.StatusBadRequest)
			return
		}
		projects, err := s.projectSvc.ListProjects(clientID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(projects)
	case http.MethodPost:
		var req struct {
			ClientID    string `json:"client_id"`
			Name        string `json:"name"`
			Description string `json:"description"`
		}
		if err := decodeJSON(r, &req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		p, err := s.projectSvc.CreateProject(req.ClientID, req.Name, req.Description)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(p)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleInvoices(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		clientID := r.URL.Query().Get("client_id")
		if clientID == "" {
			http.Error(w, "client_id query param is required", http.StatusBadRequest)
			return
		}
		invoices, err := s.invoiceSvc.ListInvoices(clientID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(invoices)
	case http.MethodPost:
		var req struct {
			ClientID  string              `json:"client_id"`
			ProjectID string              `json:"project_id"`
			TaxRate   float64             `json:"tax_rate"`
			Items     []*invoice.InvoiceItem `json:"items"`
		}
		if err := decodeJSON(r, &req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		inv, err := s.invoiceSvc.CreateInvoice(req.ClientID, req.ProjectID, req.Items, req.TaxRate)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(inv)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleTransition(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	if err := decodeJSON(r, &req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	inv, err := s.invoiceSvc.TransitionStatus(req.ID, invoice.InvoiceStatus(req.Status))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(inv)
}

func (s *Server) handlePDF(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}

	inv, err := s.invoiceSvc.GetInvoice(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	client, err := s.clientSvc.GetClient(inv.ClientID)
	if err != nil {
		http.Error(w, "client not found", http.StatusInternalServerError)
		return
	}

	path, err := s.renderer.RenderPDF(inv, client.Name, client.Address, client.TaxID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename="+inv.Number+".pdf")
	http.ServeFile(w, r, path)
}

func (s *Server) handlePayments(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		invoiceID := r.URL.Query().Get("invoice_id")
		if invoiceID == "" {
			http.Error(w, "invoice_id is required", http.StatusBadRequest)
			return
		}
		payments, err := s.paymentSvc.ListPayments(invoiceID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(payments)
	case http.MethodPost:
		var req struct {
			InvoiceID string `json:"invoice_id"`
			Amount    int64  `json:"amount"`
			Method    string `json:"method"`
		}
		if err := decodeJSON(r, &req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		p, err := s.paymentSvc.RecordPayment(req.InvoiceID, req.Amount, req.Method)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(p)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleSummary(w http.ResponseWriter, r *http.Request) {
	report, err := s.reportingSvc.GenerateFinancialSummary()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(report)
}

func (s *Server) Handler() http.Handler {
	return s.router
}
