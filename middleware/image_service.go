package middleware

import (
	"strings"

	"github.com/beego/beego/v2/server/web/context"
	"rbo-feature-slider/config"
	"rbo-feature-slider/models"
)

const (
	ContextKeyImageServiceURL = "ImageServiceURL"
	ContextKeyBuildImageFn    = "BuildListingImageURL"
)

// BuildListingImageURL constructs:
//   - {base}/{size}/{featureImage} if featureImage ends with "jpg" (case-insensitive)
//   - {base}/jpg/{size}/{featureImage} otherwise
// Returns "" if base or featureImage is empty or invalid.
func BuildListingImageURL(baseURL, featureImage, size string) string {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	img := strings.TrimLeft(strings.TrimSpace(featureImage), "/")
	sz := strings.Trim(strings.TrimSpace(size), "/")

	if base == "" || img == "" {
		return ""
	}
	if strings.HasPrefix(img, "http://") || strings.HasPrefix(img, "https://") {
		return img
	}
	if len(img) > 260 {
		return ""
	}

	if sz == "" {
		sz = "400x260"
	}

	if strings.HasSuffix(strings.ToLower(img), "jpg") {
		return base + "/" + sz + "/" + img
	}
	return base + "/jpg/" + sz + "/" + img
}

// ImageServiceMiddleware loads API::image_service_url and attaches image formatting
// metadata to the request context for controllers and downstream handlers.
func ImageServiceMiddleware(ctx *context.Context) {
	cfg := config.Load()
	ctx.Input.SetData(ContextKeyImageServiceURL, cfg.ImageServiceURL)
	ctx.Input.SetData(ContextKeyBuildImageFn, func(featureImage, size string) string {
		return BuildListingImageURL(cfg.ImageServiceURL, featureImage, size)
	})
}

// ApplyImageServiceToActivities enriches activity items and destination hero image
// using the configured image service base URL and target size.
func ApplyImageServiceToActivities(baseURL, size string, resp *models.ActivitiesAPIResponse) {
	if resp == nil {
		return
	}
	cleanedBase := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	resp.ImageServiceURL = cleanedBase

	for i := range resp.Activities {
		item := &resp.Activities[i]
		rawImg := item.FeatureImage
		if rawImg == "" {
			rawImg = item.ImageURL
		}
		if resolved := BuildListingImageURL(cleanedBase, rawImg, size); resolved != "" {
			item.ImageURL = resolved
		} else {
			item.ImageURL = ""
		}
	}

	if resp.Destination.ImageURL != "" {
		if resolved := BuildListingImageURL(cleanedBase, resp.Destination.ImageURL, "1920x775"); resolved != "" {
			resp.Destination.ImageURL = resolved
		}
	}
}