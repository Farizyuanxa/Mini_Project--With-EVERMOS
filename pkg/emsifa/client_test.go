package emsifa

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewHTTPClient_DefaultTimeout(t *testing.T) {
	client := NewHTTPClient("", nil)
	if client.baseURL != DefaultBaseURL {
		t.Fatalf("expected default baseURL %q, got %q", DefaultBaseURL, client.baseURL)
	}
	if client.httpClient == nil || client.httpClient.Timeout != 5*time.Second {
		t.Fatalf("expected 5s timeout, got %+v", client.httpClient)
	}
}

func TestHTTPClient_ProvincesRegenciesAndValidation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/provinces.json":
			_, _ = w.Write([]byte(`[{"id":"31","name":"DKI JAKARTA"},{"id":"32","name":"JAWA BARAT"}]`))
		case "/regencies/32.json":
			_, _ = w.Write([]byte(`[{"id":"3273","province_id":"32","name":"KOTA BANDUNG"}]`))
		case "/regencies/99.json":
			w.WriteHeader(http.StatusNotFound)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer srv.Close()

	client := NewHTTPClient(srv.URL, nil)

	t.Run("GetProvinces returns parsed provinces", func(t *testing.T) {
		provs, err := client.GetProvinces(context.Background())
		if err != nil {
			t.Fatalf("GetProvinces failed: %v", err)
		}
		if len(provs) != 2 || provs[1].Name != "JAWA BARAT" {
			t.Fatalf("unexpected provinces: %+v", provs)
		}
	})

	t.Run("GetRegencies returns parsed regencies", func(t *testing.T) {
		regs, err := client.GetRegencies(context.Background(), "32")
		if err != nil {
			t.Fatalf("GetRegencies failed: %v", err)
		}
		if len(regs) != 1 || regs[0].Name != "KOTA BANDUNG" {
			t.Fatalf("unexpected regencies: %+v", regs)
		}
	})

	t.Run("GetRegencies maps 404 to ErrProvinceNotFound", func(t *testing.T) {
		_, err := client.GetRegencies(context.Background(), "99")
		if !errors.Is(err, ErrProvinceNotFound) {
			t.Fatalf("expected ErrProvinceNotFound, got %v", err)
		}
	})

	t.Run("ValidateProvinceAndRegency succeeds for matching IDs", func(t *testing.T) {
		provName, regName, err := client.ValidateProvinceAndRegency(context.Background(), "32", "3273")
		if err != nil {
			t.Fatalf("ValidateProvinceAndRegency failed: %v", err)
		}
		if provName != "JAWA BARAT" || regName != "KOTA BANDUNG" {
			t.Fatalf("unexpected names: prov=%q reg=%q", provName, regName)
		}
	})

	t.Run("ValidateProvinceAndRegency rejects unknown province or regency", func(t *testing.T) {
		if _, _, err := client.ValidateProvinceAndRegency(context.Background(), "99", "3273"); !errors.Is(err, ErrProvinceNotFound) {
			t.Fatalf("expected ErrProvinceNotFound, got %v", err)
		}
		if _, _, err := client.ValidateProvinceAndRegency(context.Background(), "32", "9999"); !errors.Is(err, ErrRegencyNotFound) {
			t.Fatalf("expected ErrRegencyNotFound, got %v", err)
		}
	})
}

func TestHTTPClient_Timeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(150 * time.Millisecond)
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()

	client := NewHTTPClient(srv.URL, &http.Client{Timeout: 30 * time.Millisecond})
	_, err := client.GetProvinces(context.Background())
	if !errors.Is(err, ErrUpstreamUnavailable) {
		t.Fatalf("expected ErrUpstreamUnavailable on timeout, got %v", err)
	}
}
