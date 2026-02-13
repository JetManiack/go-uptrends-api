package uptrends

import (
	"context"
	"testing"

	openapiclient "github.com/JetManiack/go-uptrends-api"
	"github.com/stretchr/testify/assert"
)

func TestConfiguration_Methods(t *testing.T) {
	cfg := openapiclient.NewConfiguration()
	cfg.AddDefaultHeader("X-Test", "Value")
	assert.Equal(t, "Value", cfg.DefaultHeader["X-Test"])

	url, err := cfg.ServerURL(0, nil)
	assert.Nil(t, err)
	assert.Equal(t, "https://api.uptrends.com/v4", url)

	_, err = cfg.ServerURL(1, nil)
	assert.NotNil(t, err)

	// Test context indices
	ctx := context.WithValue(context.Background(), openapiclient.ContextServerIndex, 0)
	url, err = cfg.ServerURLWithContext(ctx, "")
	assert.Nil(t, err)
	assert.Equal(t, "https://api.uptrends.com/v4", url)
}
