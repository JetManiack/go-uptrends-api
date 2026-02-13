package uptrends

import (
	"context"
	openapiclient "github.com/JetManiack/go-uptrends-api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAPI_ErrorScenarios(t *testing.T) {
	t.Run("Test 400 Error Decoding", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Messages": [{"Message": "Error 1"}, {"Message": "Error 2"}]}`))
		}))
		defer server.Close()

		cfg := openapiclient.NewConfiguration()
		cfg.Servers = openapiclient.ServerConfigurations{{URL: server.URL}}
		apiClient := openapiclient.NewAPIClient(cfg)

		_, _, err := apiClient.AccountAPI.AccountGetSettings(context.Background()).Execute()
		require.NotNil(t, err)
		assert.Contains(t, err.Error(), "400 Bad Request")
	})

	t.Run("Test 404 Error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer server.Close()

		cfg := openapiclient.NewConfiguration()
		cfg.Servers = openapiclient.ServerConfigurations{{URL: server.URL}}
		apiClient := openapiclient.NewAPIClient(cfg)

		_, _, err := apiClient.AccountAPI.AccountGetSettings(context.Background()).Execute()
		require.NotNil(t, err)
		assert.Contains(t, err.Error(), "404 Not Found")
	})

	t.Run("Test Invalid JSON Response", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{invalid`))
		}))
		defer server.Close()

		cfg := openapiclient.NewConfiguration()
		cfg.Servers = openapiclient.ServerConfigurations{{URL: server.URL}}
		apiClient := openapiclient.NewAPIClient(cfg)

		_, _, err := apiClient.AccountAPI.AccountGetSettings(context.Background()).Execute()
		require.NotNil(t, err)
	})

	t.Run("Test 500 Error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("Internal Server Error"))
		}))
		defer server.Close()

		cfg := openapiclient.NewConfiguration()
		cfg.Servers = openapiclient.ServerConfigurations{{URL: server.URL}}
		apiClient := openapiclient.NewAPIClient(cfg)

		_, _, err := apiClient.AccountAPI.AccountGetSettings(context.Background()).Execute()
		require.NotNil(t, err)
		assert.Contains(t, err.Error(), "500 Internal Server Error")
	})

	t.Run("Test Request Preparation Error", func(t *testing.T) {
		cfg := openapiclient.NewConfiguration()
		cfg.Servers = openapiclient.ServerConfigurations{{URL: " :invalid-url"}}
		apiClient := openapiclient.NewAPIClient(cfg)

		_, _, err := apiClient.AccountAPI.AccountGetSettings(context.Background()).Execute()
		require.NotNil(t, err)
	})
}
