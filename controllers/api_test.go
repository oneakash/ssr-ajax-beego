package controllers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"rbo-feature-slider/config"
	"rbo-feature-slider/middleware"
	"rbo-feature-slider/models"
	"rbo-feature-slider/services"

	"github.com/beego/beego/v2/server/web"
	beegoCtx "github.com/beego/beego/v2/server/web/context"
)

func newTestAPIController(method, target, apiKeyHeader, locationParam string) (*APIController, *httptest.ResponseRecorder) {
	req := httptest.NewRequest(method, target, nil)
	if apiKeyHeader != "" {
		req.Header.Set("X-Api-Key", apiKeyHeader)
	}

	rec := httptest.NewRecorder()
	ctx := beegoCtx.NewContext()
	ctx.Reset(rec, req)
	ctx.Input.SetParam(":location", locationParam)
	middleware.ImageServiceMiddleware(ctx)

	ctrl := &APIController{}
	ctrl.Init(ctx, "APIController", "GetDestinationProperties", nil)
	ctrl.Ctx = ctx
	return ctrl, rec
}

func TestGetDestinationProperties_Unauthorized(t *testing.T) {
	_ = web.AppConfig.Set("api_key", "test-secret-key")

	ctrl, rec := newTestAPIController(
		http.MethodGet,
		"/api/v1/destination-properties/destin",
		"wrong-key",
		"destin",
	)
	ctrl.GetDestinationProperties()

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusUnauthorized, rec.Body.String())
	}

	var errResp models.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("failed to decode JSON error: %v", err)
	}
	if errResp.Error != "unauthorized" {
		t.Fatalf("error = %q, want %q", errResp.Error, "unauthorized")
	}
}

func TestGetDestinationProperties_MissingLocation(t *testing.T) {
	_ = web.AppConfig.Set("api_key", "test-secret-key")

	ctrl, rec := newTestAPIController(
		http.MethodGet,
		"/api/v1/destination-properties/",
		"test-secret-key",
		"   ",
	)
	ctrl.GetDestinationProperties()

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
}

func TestGetDestinationProperties_Success(t *testing.T) {
	_ = web.AppConfig.Set("api_key", "test-secret-key")
	_ = web.AppConfig.Set("API::image_service_url", "https://imgservice.varoom.com")
	config.Load()

	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasPrefix(r.URL.Path, "/v1/location"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"Keyword": "destin",
				"GeoInfo": map[string]any{
					"LocationSlug": "usa/florida/destin",
					"City":         "Destin",
					"State":        "Florida",
					"Country":      "USA",
				},
			})
		case strings.HasPrefix(r.URL.Path, "/v1/category/details/"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"GeoInfo": map[string]any{
					"City": "Destin",
					"Name": "Destin, Florida, USA",
				},
				"Result": map[string]any{
					"Count": 1,
					"Items": []map[string]any{
						{
							"ID": "prop-101",
							"GeoInfo": map[string]any{
								"City":    "Destin",
								"Display": "Destin, Florida, USA",
							},
							"Property": map[string]any{
								"PropertyName": "Emerald Gulf Condo",
								"PropertyType": "Condo",
								"Price":        185,
								"FeatureImage": "emerald-condo.jpg",
								"ReviewScore":  9.2,
								"Counts": map[string]any{
									"Bedroom":   2,
									"Bathroom":  2,
									"Occupancy": 6,
									"Reviews":   44,
								},
								"TopAmenities": []string{"Pool", "Beach Access"},
							},
							"Partner": map[string]any{
								"URL": "https://www.rentbyowner.com/property/101",
							},
						},
					},
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer mockUpstream.Close()

	prevClient := travelClient
	travelClient = services.NewTravelClientForTest(mockUpstream.URL, "varoom.com", 2*time.Second, mockUpstream.Client())
	defer func() { travelClient = prevClient }()

	ctrl, rec := newTestAPIController(
		http.MethodGet,
		"/api/v1/destination-properties/destin",
		"test-secret-key",
		"destin",
	)
	ctrl.GetDestinationProperties()

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var resp models.ActivitiesAPIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode 200 response: %v", err)
	}
	if len(resp.Activities) != 1 {
		t.Fatalf("activities count = %d, want 1", len(resp.Activities))
	}
	wantImg := "https://imgservice.varoom.com/400x260/emerald-condo.jpg"
	if resp.Activities[0].ImageURL != wantImg {
		t.Fatalf("ImageURL = %q, want %q", resp.Activities[0].ImageURL, wantImg)
	}
}

func TestGetDestinationProperties_UpstreamFailure(t *testing.T) {
	_ = web.AppConfig.Set("api_key", "test-secret-key")

	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`not-json`))
	}))
	defer mockUpstream.Close()

	prevClient := travelClient
	travelClient = services.NewTravelClientForTest(mockUpstream.URL, "varoom.com", 2*time.Second, mockUpstream.Client())
	defer func() { travelClient = prevClient }()

	ctrl, rec := newTestAPIController(
		http.MethodGet,
		"/api/v1/destination-properties/destin",
		"test-secret-key",
		"destin",
	)
	ctrl.GetDestinationProperties()

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusBadGateway, rec.Body.String())
	}
}