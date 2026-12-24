package geocodingapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGeocodeAndHeaders(t *testing.T) {
	var gotKey, gotCountry, gotQ string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/geocode" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		gotKey = r.Header.Get("X-Api-Key")
		gotQ = r.URL.Query().Get("q")
		gotCountry = r.URL.Query().Get("country")
		w.Header().Set("X-RateLimit-Limit", "1000000")
		w.Header().Set("X-RateLimit-Remaining", "999999")
		w.Header().Set("X-Cache", "HIT")
		w.Header().Set("X-Request-Id", "req-123")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"ok": true,
			"request_id": "req-123",
			"count": 1,
			"results": [{
				"formatted": "10 Downing Street, London, SW1A 2AA, GB",
				"lat": 51.503396,
				"lon": -0.12764,
				"type": "house",
				"confidence": 0.9912,
				"match_quality": "primary",
				"components": {
					"name": "10 Downing Street",
					"house_number": "10",
					"street": "Downing Street",
					"city": "London",
					"postcode": "SW1A 2AA",
					"country": "United Kingdom",
					"country_code": "GB"
				}
			}]
		}`))
	}))
	defer srv.Close()

	client := NewClient("gapi_test_key", WithBaseURL(srv.URL))
	resp, err := client.Geocode(context.Background(), GeocodeRequest{
		Query:   "10 Downing Street, London SW1A 2AA",
		Country: "GB",
		Limit:   1,
	})
	if err != nil {
		t.Fatalf("Geocode failed: %v", err)
	}
	if gotKey != "gapi_test_key" || gotCountry != "GB" || gotQ == "" {
		t.Fatalf("unexpected request headers/params: key=%q country=%q q=%q", gotKey, gotCountry, gotQ)
	}
	if len(resp.Results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(resp.Results))
	}
	top := resp.Results[0]
	if top.MatchQuality != MatchQualityPrimary {
		t.Fatalf("expected primary match_quality, got %q", top.MatchQuality)
	}
	if top.Confidence == nil || *top.Confidence < 0.99 {
		t.Fatalf("expected confidence >= 0.99, got %v", top.Confidence)
	}
	if resp.Meta.Limit != 1000000 || resp.Meta.Remaining != 999999 || resp.Meta.Cache != "HIT" {
		t.Fatalf("unexpected rate limit meta: %+v", resp.Meta)
	}
}

func TestReverseAndAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != "gapi_valid" {
			w.Header().Set("X-Request-Id", "err-401")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"ok":false,"error":"invalid_api_key","message":"Invalid API key format."}`))
			return
		}
		_, _ = w.Write([]byte(`{"ok":true,"request_id":"rev-1","count":1,"results":[{"formatted":"909 5TH AVE, SEATTLE, WA, 98164, US","lat":47.60625,"lon":-122.33206,"type":"house","match_quality":"primary","components":{"name":"909 5TH AVE","country_code":"US"}}]}`))
	}))
	defer srv.Close()

	badClient := NewClient("bad_key", WithBaseURL(srv.URL))
	_, err := badClient.Reverse(context.Background(), ReverseRequest{Lat: 47.6062, Lon: -122.3321, Limit: 1})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusUnauthorized || apiErr.Code != "invalid_api_key" {
		t.Fatalf("expected 401 invalid_api_key APIError, got %v", err)
	}

	okClient := NewClient("gapi_valid", WithBaseURL(srv.URL))
	res, err := okClient.Reverse(context.Background(), ReverseRequest{Lat: 47.6062, Lon: -122.3321, Limit: 1})
	if err != nil || len(res.Results) != 1 || res.Results[0].Components.CountryCode != "US" {
		t.Fatalf("expected valid US reverse result, got res=%+v err=%v", res, err)
	}
}
