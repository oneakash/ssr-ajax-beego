package middleware

import (
	"strings"
	"testing"
)

func TestBuildListingImageURL(t *testing.T) {
	tests := []struct {
		name         string
		baseURL      string
		featureImage string
		size         string
		want         string
	}{
		{
			name:         "jpg suffix uses direct size path",
			baseURL:      "https://imgservice.varoom.com/",
			featureImage: "/destin-beach.jpg",
			size:         "400x260",
			want:         "https://imgservice.varoom.com/400x260/destin-beach.jpg",
		},
		{
			name:         "uppercase JPG suffix is case-insensitive",
			baseURL:      "https://imgservice.varoom.com",
			featureImage: "photo-123.JPG",
			size:         "1920x775",
			want:         "https://imgservice.varoom.com/1920x775/photo-123.JPG",
		},
		{
			name:         "non-jpg suffix inserts /jpg/ segment",
			baseURL:      "https://imgservice.varoom.com",
			featureImage: "property-987.webp",
			size:         "400x260",
			want:         "https://imgservice.varoom.com/jpg/400x260/property-987.webp",
		},
		{
			name:         "empty size defaults to 400x260",
			baseURL:      "https://imgservice.varoom.com",
			featureImage: "cabin.png",
			size:         "",
			want:         "https://imgservice.varoom.com/jpg/400x260/cabin.png",
		},
		{
			name:         "empty baseURL returns empty string",
			baseURL:      "",
			featureImage: "cabin.jpg",
			size:         "400x260",
			want:         "",
		},
		{
			name:         "empty featureImage returns empty string",
			baseURL:      "https://imgservice.varoom.com",
			featureImage: "   ",
			size:         "400x260",
			want:         "",
		},
		{
			name:         "full http/https URL is returned directly",
			baseURL:      "https://imgservice.varoom.com",
			featureImage: "https://cdn.example.com/custom.jpg",
			size:         "400x260",
			want:         "https://cdn.example.com/custom.jpg",
		},
		{
			name:         "image longer than 260 chars returns empty string",
			baseURL:      "https://imgservice.varoom.com",
			featureImage: strings.Repeat("a", 261) + ".jpg",
			size:         "400x260",
			want:         "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := BuildListingImageURL(tc.baseURL, tc.featureImage, tc.size)
			if got != tc.want {
				t.Fatalf("BuildListingImageURL(%q, %q, %q) = %q, want %q",
					tc.baseURL, tc.featureImage, tc.size, got, tc.want)
			}
		})
	}
}