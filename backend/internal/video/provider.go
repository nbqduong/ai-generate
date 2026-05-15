package video

import "context"

type UploadTargetRequest struct {
	LectureID string
	FileName  string
}

type UploadTargetResponse struct {
	AssetID   string
	UploadURL string
}

type Provider interface {
	Name() string
	CreateUploadTarget(context.Context, UploadTargetRequest) (UploadTargetResponse, error)
}

type MockProvider struct{}

func NewMockProvider() MockProvider {
	return MockProvider{}
}

func (MockProvider) Name() string {
	return "mock"
}

func (MockProvider) CreateUploadTarget(_ context.Context, req UploadTargetRequest) (UploadTargetResponse, error) {
	return UploadTargetResponse{
		AssetID:   "mock_asset_" + req.LectureID,
		UploadURL: "https://example.invalid/upload/mock",
	}, nil
}

