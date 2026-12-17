package models

type ErrorResponse struct {
	Error string `json:"error"`
}

type LocationSeedItem struct {
	LocationKeyword        string `json:"locationkeyword"`
	LocationTitle          string `json:"locationtitle"`
	LocationDescription    string `json:"locationdescription"`
	ReadMore               string `json:"readmore"`
	StartingPriceDescription string `json:"startingPriceDescription"`
	ImgURL                 string `json:"imgurl"`
	ImgTitle               string `json:"imgtitle"`
}

type Destination struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Location    string `json:"location"`
	Slug        string `json:"slug"`
	ReadMore    string `json:"read_more,omitempty"`
	PriceLabel  string `json:"price_label,omitempty"`
	ViewAllURL  string `json:"view_all_url,omitempty"`
	PriceFrom   int    `json:"price_from,omitempty"`
	ImageURL    string `json:"image_url"`
	Caption     string `json:"caption,omitempty"`
}

// --- Upstream /v1/location response ---

type LocationLookupResponse struct {
	Keyword string `json:"Keyword"`
	GeoInfo struct {
		LocationSlug     string `json:"LocationSlug"`
		Slug             string `json:"Slug"`
		City             string `json:"City"`
		State            string `json:"State"`
		Country          string `json:"Country"`
		FormattedAddress string `json:"FormattedAddress"`
	} `json:"GeoInfo"`
}

func (l LocationLookupResponse) ResolvedSlug() string {
	if l.GeoInfo.LocationSlug != "" {
		return l.GeoInfo.LocationSlug
	}
	return l.GeoInfo.Slug
}

// --- Upstream /v1/category/details response ---

type CategoryDetailsResponse struct {
	GeoInfo struct {
		City          string `json:"City"`
		State         string `json:"State"`
		Country       string `json:"Country"`
		Name          string `json:"Name"`
		LocationSlug  string `json:"LocationSlug"`
		PropertyCount int    `json:"PropertyCount"`
		ActivityCount int    `json:"ActivityCount"`
	} `json:"GeoInfo"`
	Result struct {
		Count int                    `json:"Count"`
		Items []UpstreamPropertyItem `json:"Items"`
	} `json:"Result"`
}

type UpstreamPropertyItem struct {
	ID      string `json:"ID"`
	GeoInfo struct {
		City               string `json:"City"`
		Display            string `json:"Display"`
		DistanceFromCenter string `json:"DistanceFromCenter"`
	} `json:"GeoInfo"`
	Property struct {
		PropertyName      string  `json:"PropertyName"`
		PropertySlug      string  `json:"PropertySlug"`
		PropertyType      string  `json:"PropertyType"`
		Price             float64 `json:"Price"`
		CachePrice        float64 `json:"CachePrice"`
		FeatureImage      string  `json:"FeatureImage"`
		ReviewScore       float64 `json:"ReviewScore"`
		PropertyAttribute string  `json:"PropertyAttribute"`
		Counts            struct {
			Bedroom   int `json:"Bedroom"`
			Bathroom  int `json:"Bathroom"`
			Occupancy int `json:"Occupancy"`
			Reviews   int `json:"Reviews"`
		} `json:"Counts"`
		TopAmenities []string `json:"TopAmenities"`
	} `json:"Property"`
	Partner struct {
		URL      string `json:"URL"`
		CacheURL string `json:"CacheURL"`
	} `json:"Partner"`
}

// --- API response returned to the frontend ---

type ActivityItem struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Location     string   `json:"location"`
	PropertyType string   `json:"property_type,omitempty"`
	Price        float64  `json:"price"`
	FeatureImage string   `json:"feature_image,omitempty"`
	ImageURL     string   `json:"image_url"`
	URL          string   `json:"url"`
	PartnerName  string   `json:"partner_name,omitempty"`
	ReviewScore  float64  `json:"review_score,omitempty"`
	ReviewsCount int      `json:"reviews_count,omitempty"`
	Bedroom      int      `json:"bedroom,omitempty"`
	Bathroom     int      `json:"bathroom,omitempty"`
	Occupancy    int      `json:"occupancy,omitempty"`
	TopAmenities []string `json:"top_amenities,omitempty"`
}

type ActivitiesAPIResponse struct {
	Location        string         `json:"location"`
	Slug            string         `json:"slug"`
	ImageServiceURL string         `json:"image_service_url,omitempty"`
	ViewAllURL      string         `json:"view_all_url,omitempty"`
	Count           int            `json:"count"`
	Destination     Destination    `json:"destination"`
	Activities      []ActivityItem `json:"activities"`
}