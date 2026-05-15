package payment

import "context"

type CheckoutSessionRequest struct {
	UserID   string
	CourseID string
}

type CheckoutSessionResponse struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}

type Provider interface {
	Name() string
	CreateCheckoutSession(context.Context, CheckoutSessionRequest) (CheckoutSessionResponse, error)
}

type MockProvider struct{}

func NewMockProvider() MockProvider {
	return MockProvider{}
}

func (MockProvider) Name() string {
	return "mock"
}

func (MockProvider) CreateCheckoutSession(_ context.Context, _ CheckoutSessionRequest) (CheckoutSessionResponse, error) {
	return CheckoutSessionResponse{
		ID:  "mock_checkout_session",
		URL: "/checkout/success?provider=mock",
	}, nil
}
