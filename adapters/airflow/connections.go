package airflow

import (
	"context"
	"errors"
	"net/http"

	"github.com/jeisenman/q2_bench/workflows/prodsupport"
)

// CheckConnection verifies API access with one bounded authenticated DAG listing.
func CheckConnection(ctx context.Context, configurationPath string, environment Environment) error {
	credentials, err := LoadConnection(configurationPath, environment, nil)
	if err != nil {
		return errors.New("Airflow connection is not configured")
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	response, err := (HTTPTransport{Client: client}).Request(ctx, credentials, "GET", "/api/v1/dags?limit=1", nil)
	if err != nil {
		var status *HTTPStatusError
		if errors.As(err, &status) && (status.StatusCode == http.StatusUnauthorized || status.StatusCode == http.StatusForbidden) {
			return errors.New("Airflow rejected access")
		}
		return errors.New("Airflow API request failed")
	}
	document, ok := response.(map[string]any)
	if !ok {
		return errors.New("Airflow returned an invalid DAG listing")
	}
	if _, ok := document["dags"].([]any); !ok {
		return errors.New("Airflow returned an invalid DAG listing")
	}
	return nil
}

// NewProductionSource builds US and Canada Airflow connections from configuration.
func NewProductionSource(configurationPath string) (*Source, error) {
	if configurationPath == "" {
		configurationPath = "configurations.yaml"
	}
	us, err := LoadConnection(configurationPath, ProdUS, nil)
	if err != nil {
		return nil, err
	}
	ca, err := LoadConnection(configurationPath, ProdCA, nil)
	if err != nil {
		return nil, err
	}
	return NewSource([]RegionConfig{
		{Region: prodsupport.US01, Credentials: us},
		{Region: prodsupport.CA02, Credentials: ca},
	}, nil), nil
}
