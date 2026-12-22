package controllers

import (
	"context"
	"crypto/subtle"
	"errors"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"rbo-feature-slider/config"
	"rbo-feature-slider/middleware"
	"rbo-feature-slider/models"
	"rbo-feature-slider/services"

	"github.com/beego/beego/v2/server/web"
)

type APIController struct {
	web.Controller
}

var travelClient = services.NewTravelClientFromConfig()

type ipRateLimiter struct {
	mu          sync.Mutex
	visitors    map[string][]time.Time
	window      time.Duration
	maxRequests int
}

func newIPRateLimiter(window time.Duration, maxRequests int) *ipRateLimiter {
	return &ipRateLimiter{
		visitors:    make(map[string][]time.Time),
		window:      window,
		maxRequests: maxRequests,
	}
}

func (l *ipRateLimiter) allow(ip string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	cutoff := now.Add(-l.window)
	entries := l.visitors[ip]
	kept := entries[:0]
	for _, ts := range entries {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}

	if len(kept) >= l.maxRequests {
		l.visitors[ip] = kept
		return false
	}

	kept = append(kept, now)
	l.visitors[ip] = kept
	return true
}

var destinationPropsLimiter = newIPRateLimiter(time.Minute, 60)

func extractClientIP(r *http.Request) string {
	if r == nil {
		return "unknown"
	}
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		if ip := strings.TrimSpace(parts[0]); ip != "" {
			return ip
		}
	}
	if host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr)); err == nil && host != "" {
		return host
	}
	if addr := strings.TrimSpace(r.RemoteAddr); addr != "" {
		return addr
	}
	return "unknown"
}

func isAllowedOwnDomain(r *http.Request) bool {
	if r == nil {
		return false
	}
	allowedHosts := map[string]bool{}
	if h := strings.ToLower(strings.TrimSpace(r.Host)); h != "" {
		allowedHosts[h] = true
		if bare, _, err := net.SplitHostPort(h); err == nil && bare != "" {
			allowedHosts[bare] = true
		}
	}
	if cfgHost := strings.ToLower(strings.TrimSpace(web.AppConfig.DefaultString("app_host", ""))); cfgHost != "" {
		if parsed, err := url.Parse(cfgHost); err == nil && parsed.Host != "" {
			cfgHost = strings.ToLower(parsed.Host)
		}
		allowedHosts[cfgHost] = true
		if bare, _, err := net.SplitHostPort(cfgHost); err == nil && bare != "" {
			allowedHosts[bare] = true
		}
	}

	for _, headerName := range []string{"Origin", "Referer"} {
		raw := strings.TrimSpace(r.Header.Get(headerName))
		if raw == "" {
			continue
		}
		parsed, err := url.Parse(raw)
		if err != nil || parsed.Host == "" {
			continue
		}
		candidate := strings.ToLower(parsed.Host)
		if allowedHosts[candidate] {
			return true
		}
		if bare, _, splitErr := net.SplitHostPort(candidate); splitErr == nil && allowedHosts[bare] {
			return true
		}
	}
	return false
}

func (c *APIController) GetDestinationProperties() {
	expectedKey := strings.TrimSpace(web.AppConfig.DefaultString("api_key", ""))
	if expectedKey == "" {
		c.writeJSON(http.StatusUnauthorized, models.ErrorResponse{Error: "unauthorized"})
		return
	}

	clientIP := extractClientIP(c.Ctx.Request)
	if !destinationPropsLimiter.allow(clientIP, time.Now()) {
		c.writeJSON(http.StatusTooManyRequests, models.ErrorResponse{Error: "too many requests"})
		return
	}

	providedKey := c.Ctx.Input.Header("X-Api-Key")
	if providedKey != "" {
		if subtle.ConstantTimeCompare([]byte(providedKey), []byte(expectedKey)) != 1 {
			c.writeJSON(http.StatusUnauthorized, models.ErrorResponse{Error: "unauthorized"})
			return
		}
	} else {
		if c.Ctx.Input.Header("X-Requested-With") != "XMLHttpRequest" || !isAllowedOwnDomain(c.Ctx.Request) {
			c.writeJSON(http.StatusUnauthorized, models.ErrorResponse{Error: "unauthorized"})
			return
		}
	}

	location := strings.TrimSpace(c.Ctx.Input.Param(":location"))
	if location == "" {
		c.writeJSON(http.StatusBadRequest, models.ErrorResponse{Error: "location is required"})
		return
	}

	type fetchOutcome struct {
		resp models.ActivitiesAPIResponse
		err  error
	}

	outCh := make(chan fetchOutcome, 1)
	go func(reqCtx context.Context, loc string) {
		res, err := travelClient.FetchActivitiesAsync(reqCtx, loc)
		outCh <- fetchOutcome{resp: res, err: err}
	}(c.Ctx.Request.Context(), location)

	var outcome fetchOutcome
	select {
	case <-c.Ctx.Request.Context().Done():
		log.Printf("GetDestinationProperties context error for location=%q: %v", location, c.Ctx.Request.Context().Err())
		c.writeJSON(http.StatusGatewayTimeout, models.ErrorResponse{Error: "request timed out"})
		return
	case outcome = <-outCh:
	}

	if outcome.err != nil {
		log.Printf("GetDestinationProperties upstream error for location=%q: %v", location, outcome.err)
		if errors.Is(outcome.err, context.DeadlineExceeded) {
			c.writeJSON(http.StatusGatewayTimeout, models.ErrorResponse{Error: "upstream service timeout"})
			return
		}
		c.writeJSON(http.StatusBadGateway, models.ErrorResponse{Error: "failed to load destination properties"})
		return
	}

	imageServiceURL := config.DefaultImageServiceURL
	if cfg, err := config.Load(); err == nil && cfg.ImageServiceURL != "" {
		imageServiceURL = cfg.ImageServiceURL
	}
	if fromCtx, ok := c.Ctx.Input.GetData(middleware.ContextKeyImageServiceURL).(string); ok && fromCtx != "" {
		imageServiceURL = strings.TrimRight(fromCtx, "/")
	}

	middleware.ApplyImageServiceToActivities(imageServiceURL, "400x260", &outcome.resp)
	c.writeJSON(http.StatusOK, outcome.resp)
}

func (c *APIController) writeJSON(status int, payload any) {
	c.Ctx.Output.SetStatus(status)
	c.Data["json"] = payload
	_ = c.ServeJSON()
}