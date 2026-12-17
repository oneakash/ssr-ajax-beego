package controllers

import (
	"encoding/json"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/beego/beego/v2/server/web"
	"rbo-feature-slider/config"
	"rbo-feature-slider/middleware"
	"rbo-feature-slider/models"
	"rbo-feature-slider/services"
)

type MainController struct {
	web.Controller
}

var pageTravelClient = services.NewTravelClientFromConfig()

func loadAndShuffleSeeds(jsonPath string) ([]models.LocationSeedItem, error) {
	raw, err := os.ReadFile(jsonPath)
	if err != nil {
		return nil, err
	}

	var seeds []models.LocationSeedItem
	if err := json.Unmarshal(raw, &seeds); err != nil {
		return nil, err
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := len(seeds) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		seeds[i], seeds[j] = seeds[j], seeds[i]
	}

	return seeds, nil
}

func normalizeStaticAssetURL(rawURL string) string {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return "/static/img/placeholder.jpg"
	}
	if strings.HasPrefix(trimmed, "http://") || strings.HasPrefix(trimmed, "https://") || strings.HasPrefix(trimmed, "data:") {
		return trimmed
	}
	cleaned := strings.TrimLeft(trimmed, "/")
	if strings.HasPrefix(cleaned, "static/") {
		return "/" + cleaned
	}
	return "/static/" + cleaned
}

func seedsToDestinations(seeds []models.LocationSeedItem) ([]models.Destination, []string) {
	dests := make([]models.Destination, 0, len(seeds))
	keywords := make([]string, 0, len(seeds))

	for _, s := range seeds {
		kw := strings.TrimSpace(s.LocationKeyword)
		if kw == "" {
			continue
		}
		locLabel := strings.TrimPrefix(s.ReadMore, "Read more about ")
		if strings.TrimSpace(locLabel) == "" {
			locLabel = kw
		}

		dests = append(dests, models.Destination{
			Title:       s.LocationTitle,
			Description: s.LocationDescription,
			Location:    locLabel,
			Slug:        kw,
			ReadMore:    s.ReadMore,
			PriceLabel:  s.StartingPriceDescription,
			ImageURL:    normalizeStaticAssetURL(s.ImgURL),
			Caption:     s.ImgTitle,
		})
		keywords = append(keywords, kw)
	}

	return dests, keywords
}

func (c *MainController) Get() {
	apiKey, _ := web.AppConfig.String("api_key")

	imageServiceURL := strings.TrimRight(web.AppConfig.DefaultString("API::image_service_url", config.DefaultImageServiceURL), "/")
	if fromCtx, ok := c.Ctx.Input.GetData(middleware.ContextKeyImageServiceURL).(string); ok && fromCtx != "" {
		imageServiceURL = strings.TrimRight(fromCtx, "/")
	}

	seedPath := filepath.Join("static", "location_destinations.json")
	seeds, err := loadAndShuffleSeeds(seedPath)

	var destinations []models.Destination
	var keywords []string

	if err == nil && len(seeds) > 0 {
		destinations, keywords = seedsToDestinations(seeds)
	} else {
		fallbackCatalog, catErr := pageTravelClient.FetchCatalogAsync(c.Ctx.Request.Context(), services.DefaultDestinationKeywords)
		if catErr == nil {
			destinations = fallbackCatalog
			for _, d := range fallbackCatalog {
				if d.Slug != "" {
					keywords = append(keywords, d.Slug)
				}
			}
		} else {
			destinations = []models.Destination{}
		}
	}

	// Enrich with live property counts/pricing if available without losing shuffled seed content
	if len(keywords) > 0 {
		if liveCatalog, liveErr := pageTravelClient.FetchCatalogAsync(c.Ctx.Request.Context(), keywords); liveErr == nil {
			bySlug := make(map[string]models.Destination, len(liveCatalog))
			for _, item := range liveCatalog {
				bySlug[strings.ToLower(item.Slug)] = item
			}
			for i := range destinations {
				if liveItem, ok := bySlug[strings.ToLower(destinations[i].Slug)]; ok {
					if liveItem.PriceFrom > 0 {
						destinations[i].PriceFrom = liveItem.PriceFrom
					}
					if liveItem.ViewAllURL != "" {
						destinations[i].ViewAllURL = liveItem.ViewAllURL
					}
				}
			}
		}
	}

	c.Data["PageTitle"] = "Featured Vacation Destinations | Rent By Owner"
	c.Data["Destinations"] = destinations
	if len(destinations) > 0 {
		c.Data["InitialDest"] = destinations[0]
	}
	c.Data["APIKey"] = apiKey
	c.Data["ImageServiceUrl"] = imageServiceURL
	c.TplName = "index.tpl"
}