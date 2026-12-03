package order

import (
	"context"
	"net/http"

	"github.com/mercadopago/sdk-go/pkg/internal/httpclient"
)

const urlEvents = urlWithOrderID + "/events"

// EventRequest represents the request body for simulating a final status of an
// order created with test credentials.
type EventRequest struct {
	// Status is the final status to simulate for the order. Required.
	Status string `json:"status"`

	// PaymentMethodType is the optional type of payment method to simulate.
	PaymentMethodType string `json:"payment_method_type,omitempty"`

	// Installments is the optional number of installments for the payment.
	// Only applies when PaymentMethodType is credit_card.
	Installments int `json:"installments,omitempty"`

	// PaymentMethodID is the optional card brand or payment method to simulate.
	PaymentMethodID string `json:"payment_method_id,omitempty"`

	// StatusDetail is the optional status detail to simulate.
	StatusDetail string `json:"status_detail,omitempty"`
}

// EventsClient defines the methods to simulate order status events.
type EventsClient interface {
	// SimulateStatus simulates a final status for an order created with test
	// credentials. It is a POST request to the endpoint:
	// https://api.mercadopago.com/v1/orders/{orderID}/events
	SimulateStatus(ctx context.Context, orderID string, request EventRequest) error
}

// SimulateStatus implements [EventsClient] on the concrete order client.
func (c *client) SimulateStatus(ctx context.Context, orderID string, request EventRequest) error {
	pathParams := map[string]string{
		"orderID": orderID,
	}
	requestData := httpclient.RequestData{
		Body:       request,
		Method:     http.MethodPost,
		URL:        urlEvents,
		PathParams: pathParams,
	}

	_, err := httpclient.DoRequest[any](ctx, c.cfg, requestData)
	return err
}
