package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"rbo-feature-slider/config"
	"rbo-feature-slider/models"

	"github.com/beego/beego/v2/server/web"
)

var (
	ErrLocationNotFound = errors.New("location slug not found in TravelAPI response")
	ErrUpstreamFailed   = errors.New("upstream TravelAPI request failed")
)

// Unlimited destination keywords resolved from TravelAPI.
var DefaultDestinationKeywords = []string{
	"destin",
	"gatlinburg",
	"montevideo",
	"kuala-lumpur",
	"tokyo",
	"barcelona",
}

type TravelClient struct {
	baseURL        string
	origin         string
	outboundAPIKey string
	timeout        time.Duration
	httpClient     *http.Client
}

type activitiesResult struct {
	payload models.ActivitiesAPIResponse
	err     error
}

type catalogResult struct {
	destinations []models.Destination
	err          error
}

func NewTravelClientFromConfig() *TravelClient {
	cfg, err := config.Load()
	if err != nil {
		cfg = config.AppConfig{
			TravelAPIBase:   config.DefaultTravelAPIBaseURL,
			TravelAPIOrigin: config.DefaultTravelAPIOrigin,
			Timeout:         time.Duration(config.DefaultTimeoutSeconds) * time.Second,
		}
	}

	if legacyBase, baseErr := web.AppConfig.String("travel_api_base_url"); baseErr == nil && strings.TrimSpace(legacyBase) != "" {
		cfg.TravelAPIBase = strings.TrimRight(strings.TrimSpace(legacyBase), "/")
	}
	if legacyOrigin, originErr := web.AppConfig.String("travel_api_origin"); originErr == nil && strings.TrimSpace(legacyOrigin) != "" {
		cfg.TravelAPIOrigin = strings.TrimSpace(legacyOrigin)
	}
	if timeoutMs, msErr := web.AppConfig.Int("travel_api_timeout_ms"); msErr == nil && timeoutMs > 0 {
		cfg.Timeout = time.Duration(timeoutMs) * time.Millisecond
	}

	outboundKey := strings.TrimSpace(web.AppConfig.DefaultString("TravelAPI::api_key", ""))
	if outboundKey == "" {
		outboundKey = strings.TrimSpace(web.AppConfig.DefaultString("travel_api_key", ""))
	}

	return &TravelClient{
		baseURL:        cfg.TravelAPIBase,
		origin:         cfg.TravelAPIOrigin,
		outboundAPIKey: outboundKey,
		timeout:        cfg.Timeout,
		httpClient: &http.Client{
			Timeout: cfg.Timeout,
		},
	}
}

func NewTravelClientForTest(baseURL, origin string, timeout time.Duration, httpClient *http.Client) *TravelClient {
	client := httpClient
	if client == nil {
		client = &http.Client{Timeout: timeout}
	}
	return &TravelClient{
		baseURL:    strings.TrimRight(baseURL, "/"),
		origin:     origin,
		timeout:    timeout,
		httpClient: client,
	}
}

func NewTravelClientForTestWithKey(baseURL, origin, outboundKey string, timeout time.Duration, httpClient *http.Client) *TravelClient {
	tc := NewTravelClientForTest(baseURL, origin, timeout, httpClient)
	tc.outboundAPIKey = outboundKey
	return tc
}

func (tc *TravelClient) FetchCatalogAsync(parentCtx context.Context, keywords []string) ([]models.Destination, error) {
	if len(keywords) == 0 {
		keywords = DefaultDestinationKeywords
	}

	ctx, cancel := context.WithTimeout(parentCtx, tc.timeout)
	defer cancel()

	ch := make(chan catalogResult, 1)

	go func() {
		dests, err := tc.buildCatalog(ctx, keywords)
		ch <- catalogResult{destinations: dests, err: err}
	}()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case res := <-ch:
		return res.destinations, res.err
	}
}

func (tc *TravelClient) buildCatalog(ctx context.Context, keywords []string) ([]models.Destination, error) {
	type indexedDest struct {
		idx  int
		dest models.Destination
		ok   bool
	}

	results := make([]indexedDest, len(keywords))
	var wg sync.WaitGroup

	for i, kw := range keywords {
		wg.Add(1)
		go func(idx int, keyword string) {
			defer wg.Done()

			locURL := fmt.Sprintf("%s/v1/location?keyword=%s", tc.baseURL, url.QueryEscape(keyword))
			var locResp models.LocationLookupResponse
			if err := tc.getJSON(ctx, locURL, &locResp); err != nil {
				return
			}

			rawSlug := strings.Trim(strings.TrimSpace(locResp.ResolvedSlug()), "/")
			if rawSlug == "" {
				return
			}

			colonSlug := strings.ReplaceAll(rawSlug, "/", ":")
			catURL := fmt.Sprintf("%s/v1/category/details/%s?items=1", tc.baseURL, colonSlug)
			var catResp models.CategoryDetailsResponse
			if err := tc.getJSON(ctx, catURL, &catResp); err != nil {
				return
			}

			dest := buildHeroDestination(keyword, rawSlug, locResp, catResp)
			dest.Slug = keyword
			results[idx] = indexedDest{
				idx:  idx,
				dest: dest,
				ok:   true,
			}
		}(i, kw)
	}

	wg.Wait()

	out := make([]models.Destination, 0, len(keywords))
	for _, r := range results {
		if r.ok {
			out = append(out, r.dest)
		}
	}

	if len(out) == 0 {
		return nil, ErrUpstreamFailed
	}
	return out, nil
}

func (tc *TravelClient) FetchActivitiesAsync(parentCtx context.Context, keyword string) (models.ActivitiesAPIResponse, error) {
	ctx, cancel := context.WithTimeout(parentCtx, tc.timeout)
	defer cancel()

	ch := make(chan activitiesResult, 1)

	go func() {
		data, err := tc.fetchActivities(ctx, keyword)
		ch <- activitiesResult{payload: data, err: err}
	}()

	select {
	case <-ctx.Done():
		return models.ActivitiesAPIResponse{}, ctx.Err()
	case res := <-ch:
		return res.payload, res.err
	}
}

func (tc *TravelClient) fetchActivities(ctx context.Context, keyword string) (models.ActivitiesAPIResponse, error) {
	locURL := fmt.Sprintf("%s/v1/location?keyword=%s", tc.baseURL, url.QueryEscape(keyword))
	var locResp models.LocationLookupResponse
	if err := tc.getJSON(ctx, locURL, &locResp); err != nil {
		return models.ActivitiesAPIResponse{}, err
	}

	rawSlug := strings.Trim(strings.TrimSpace(locResp.ResolvedSlug()), "/")
	if rawSlug == "" {
		return models.ActivitiesAPIResponse{}, ErrLocationNotFound
	}

	colonSlug := strings.ReplaceAll(rawSlug, "/", ":")
	catURL := fmt.Sprintf("%s/v1/category/details/%s?items=1", tc.baseURL, colonSlug)

	type catFetch struct {
		resp models.CategoryDetailsResponse
		err  error
	}
	catCh := make(chan catFetch, 1)

	go func() {
		var catResp models.CategoryDetailsResponse
		err := tc.getJSON(ctx, catURL, &catResp)
		catCh <- catFetch{resp: catResp, err: err}
	}()

	var catRes catFetch
	select {
	case <-ctx.Done():
		return models.ActivitiesAPIResponse{}, ctx.Err()
	case catRes = <-catCh:
		if catRes.err != nil {
			return models.ActivitiesAPIResponse{}, catRes.err
		}
	}

	destCh := make(chan models.Destination, 1)
	itemsCh := make(chan []models.ActivityItem, 1)

	go func() {
		destCh <- buildHeroDestination(keyword, rawSlug, locResp, catRes.resp)
	}()

	go func() {
		itemsCh <- buildActivityItems(catRes.resp)
	}()

	var dest models.Destination
	var items []models.ActivityItem
	for i := 0; i < 2; i++ {
		select {
		case <-ctx.Done():
			return models.ActivitiesAPIResponse{}, ctx.Err()
		case d := <-destCh:
			dest = d
		case list := <-itemsCh:
			items = list
		}
	}

	displayLoc := dest.Location
	if displayLoc == "" {
		displayLoc = catRes.resp.GeoInfo.Name
	}

	return models.ActivitiesAPIResponse{
		Location:    displayLoc,
		Slug:        rawSlug,
		ViewAllURL:  dest.ViewAllURL,
		Count:       len(items),
		Destination: dest,
		Activities:  items,
	}, nil
}

func buildHeroDestination(
	keyword string,
	rawSlug string,
	locResp models.LocationLookupResponse,
	catResp models.CategoryDetailsResponse,
) models.Destination {
	city := catResp.GeoInfo.City
	if city == "" {
		city = locResp.GeoInfo.City
	}
	if city == "" {
		city = keyword
	}

	displayLoc := catResp.GeoInfo.Name
	if displayLoc == "" {
		displayLoc = locResp.GeoInfo.FormattedAddress
	}
	if displayLoc == "" {
		displayLoc = city
	}

	var minPrice int
	var firstImage string
	var firstAttr string
	var firstPartnerURL string
	for _, item := range catResp.Result.Items {
		p := item.Property.Price
		if p == 0 {
			p = item.Property.CachePrice
		}
		if p > 0 {
			pi := int(p)
			if minPrice == 0 || pi < minPrice {
				minPrice = pi
			}
		}
		if firstImage == "" {
			if img := buildImageURL(item.Property.FeatureImage); img != "" {
				firstImage = img
			}
		}
		if firstAttr == "" && item.Property.PropertyAttribute != "" {
			firstAttr = item.Property.PropertyAttribute
		}
		if firstPartnerURL == "" {
			if item.Partner.URL != "" {
				firstPartnerURL = item.Partner.URL
			} else if item.Partner.CacheURL != "" {
				firstPartnerURL = item.Partner.CacheURL
			}
		}
	}

	caption := fmt.Sprintf("%d properties available in %s", catResp.Result.Count, displayLoc)
	if firstAttr != "" {
		caption = fmt.Sprintf("%s • %s", firstAttr, displayLoc)
	}

	return models.Destination{
		Title:       fmt.Sprintf("Explore %s", city),
		Description: fmt.Sprintf("Discover vacation rentals, homes, and stays in %s (%d listings available).", displayLoc, catResp.Result.Count),
		Location:    displayLoc,
		Slug:        rawSlug,
		ViewAllURL:  firstPartnerURL,
		PriceFrom:   minPrice,
		ImageURL:    firstImage,
		Caption:     caption,
	}
}

func buildActivityItems(catResp models.CategoryDetailsResponse) []models.ActivityItem {
	items := make([]models.ActivityItem, 0, len(catResp.Result.Items))
	for _, raw := range catResp.Result.Items {
		price := raw.Property.Price
		if price == 0 {
			price = raw.Property.CachePrice
		}
		targetURL := raw.Partner.URL
		if targetURL == "" {
			targetURL = raw.Partner.CacheURL
		}

		items = append(items, models.ActivityItem{
			ID:           raw.ID,
			Title:        raw.Property.PropertyName,
			Location:     raw.GeoInfo.Display,
			PropertyType: raw.Property.PropertyType,
			Price:        price,
			FeatureImage: raw.Property.FeatureImage,
			ImageURL:     buildImageURL(raw.Property.FeatureImage),
			URL:          targetURL,
			PartnerName:  detectPartnerName(targetURL),
			ReviewScore:  raw.Property.ReviewScore,
			ReviewsCount: raw.Property.Counts.Reviews,
			Bedroom:      raw.Property.Counts.Bedroom,
			Bathroom:     raw.Property.Counts.Bathroom,
			Occupancy:    raw.Property.Counts.Occupancy,
			TopAmenities: raw.Property.TopAmenities,
		})
	}
	return items
}

func detectPartnerName(rawURL string) string {
	lower := strings.ToLower(rawURL)
	switch {
	case strings.Contains(lower, "booking.com"):
		return "Booking.com"
	case strings.Contains(lower, "vrbo.com"):
		return "Vrbo"
	case strings.Contains(lower, "expedia.com"):
		return "Expedia"
	default:
		return "Partner"
	}
}

func buildImageURL(featureImage string) string {
	img := strings.TrimSpace(featureImage)
	if img == "" {
		return ""
	}
	if strings.HasPrefix(img, "http://") || strings.HasPrefix(img, "https://") {
		return img
	}
	if strings.ContainsAny(img, "=/+") || len(img) > 140 {
		return ""
	}
	return "https://imgservice.varoom.com/400x260/" + img
}

func (tc *TravelClient) applyOutboundHeaders(req *http.Request) {
	if req == nil {
		return
	}
	req.Header.Set("Accept", "application/json")
	if tc.origin != "" {
		req.Header.Set("Origin", tc.origin)
		cleanOrigin := strings.TrimPrefix(strings.TrimPrefix(tc.origin, "https://"), "http://")
		req.Header.Set("Referer", "https://"+cleanOrigin+"/")
	}
	if tc.outboundAPIKey != "" {
		req.Header.Set("X-Api-Key", tc.outboundAPIKey)
	}
}

func (tc *TravelClient) getJSON(ctx context.Context, targetURL string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUpstreamFailed, err)
	}
	tc.applyOutboundHeaders(req)

	resp, err := tc.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("%w: HTTP %d", ErrUpstreamFailed, resp.StatusCode)
	}

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("%w: invalid JSON: %v", ErrUpstreamFailed, err)
	}

	return nil
}