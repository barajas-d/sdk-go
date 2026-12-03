package order

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/mercadopago/sdk-go/pkg/config"
	"github.com/mercadopago/sdk-go/pkg/internal/httpclient"
)

func TestSimulateStatusWire(t *testing.T) {
	calls := 0

	mock := &httpclient.Mock{
		DoMock: func(req *http.Request) (*http.Response, error) {
			calls++

			if req.Method != http.MethodPost {
				t.Errorf("req.Method = %v, want %v", req.Method, http.MethodPost)
			}

			wantURL := "https://api.mercadopago.com/v1/orders/01HZX9T6V4W4V2ZKX1N7R3B6QF/events"
			if req.URL.String() != wantURL {
				t.Errorf("req.URL = %v, want %v", req.URL.String(), wantURL)
			}

			var got map[string]any
			if err := json.NewDecoder(req.Body).Decode(&got); err != nil {
				t.Errorf("json.NewDecoder(req.Body).Decode() error = %v", err)
			}

			if got["status"] != "processed" {
				t.Errorf("status = %v, want processed", got["status"])
			}
			if got["payment_method_type"] != "credit_card" {
				t.Errorf("payment_method_type = %v, want credit_card", got["payment_method_type"])
			}
			if got["installments"] != float64(3) {
				t.Errorf("installments = %v, want 3", got["installments"])
			}
			if got["payment_method_id"] != "visa" {
				t.Errorf("payment_method_id = %v, want visa", got["payment_method_id"])
			}
			if got["status_detail"] != "accredited" {
				t.Errorf("status_detail = %v, want accredited", got["status_detail"])
			}

			return &http.Response{
				StatusCode: http.StatusNoContent,
				Body:       http.NoBody,
				Header:     make(http.Header),
			}, nil
		},
	}

	cfg, err := config.New("ACCESS_TOKEN", config.WithHTTPClient(mock))
	if err != nil {
		t.Fatalf("config.New() error = %v", err)
	}

	client := NewClient(cfg)

	eventsClient, ok := client.(EventsClient)
	if !ok {
		t.Fatalf("client does not implement EventsClient")
	}

	request := EventRequest{
		Status:            "processed",
		PaymentMethodType: "credit_card",
		Installments:      3,
		PaymentMethodID:   "visa",
		StatusDetail:      "accredited",
	}

	if err := eventsClient.SimulateStatus(context.Background(), "01HZX9T6V4W4V2ZKX1N7R3B6QF", request); err != nil {
		t.Errorf("SimulateStatus() error = %v", err)
	}

	if calls != 1 {
		t.Errorf("mock calls = %v, want 1", calls)
	}
}
