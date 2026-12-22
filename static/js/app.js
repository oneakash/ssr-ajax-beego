import { createSlider } from "./slider.js";

const featureArea = document.getElementById("js-feature-area");
const apiKey = featureArea?.dataset.apiKey || "";
const imageServiceBase = (featureArea?.dataset.imageServiceUrl || "").trim().replace(/\/+$/, "");

const heroTitle = document.getElementById("js-hero-title");
const heroDesc = document.getElementById("js-hero-desc");
const heroPrice = document.getElementById("js-hero-price");
const heroCta = document.getElementById("js-hero-cta");
const heroReadMore = document.getElementById("js-hero-readmore");
const heroSliderEl = document.getElementById("js-hero-slider");

const tilesSliderEl = document.getElementById("js-tiles-slider");
const tilesTrack = document.getElementById("js-tiles-track");

const FALLBACK_IMG = "/static/img/placeholder.jpg";
const MAX_TILES_PER_LOCATION = 4;

const destinationCache = new Map();
let debounceTimer = null;
let activeFetchController = null;
let mobileTilesSlider = null;

function escapeHTML(str) {
  return String(str ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;");
}

function normalizeLocationSlug(rawSlug) {
  if (!rawSlug) return "";
  const decoded = decodeURIComponent(String(rawSlug)).trim().toLowerCase();
  const parts = decoded.split("/").filter(Boolean);
  return parts.length > 0 ? parts[parts.length - 1] : decoded;
}

function resolveAssetOrCdnUrl(baseUrl, rawPath, size = "400x260", fallback = FALLBACK_IMG) {
  const img = String(rawPath || "").trim();
  if (!img) return fallback;

  if (img.startsWith("http://") || img.startsWith("https://") || img.startsWith("data:")) {
    return img;
  }

  const withoutLeadingSlash = img.replace(/^\/+/, "");
  if (withoutLeadingSlash.startsWith("static/")) {
    return `/${withoutLeadingSlash}`;
  }

  const base = String(baseUrl || "").trim().replace(/\/+$/, "");
  const sz = String(size || "400x260").trim().replace(/^\/+|\/+$/g, "");
  if (!base) return `/static/${withoutLeadingSlash}`;
  if (withoutLeadingSlash.length > 260) return fallback;

  if (withoutLeadingSlash.toLowerCase().endsWith("jpg")) {
    return `${base}/${sz}/${withoutLeadingSlash}`;
  }
  return `${base}/jpg/${sz}/${withoutLeadingSlash}`;
}

function renderShimmer() {
  if (!tilesTrack) return;
  tilesTrack.innerHTML = Array.from({ length: MAX_TILES_PER_LOCATION })
    .map(() => `<div class="tile-skeleton" aria-hidden="true"></div>`)
    .join("");
}

function renderError(message) {
  if (!tilesTrack) return;
  tilesTrack.innerHTML = `
    <div class="tiles-status error" role="alert">
      <p>${escapeHTML(message)}</p>
    </div>
  `;
}

function extractActivities(payload) {
  if (!payload || typeof payload !== "object") return [];
  if (Array.isArray(payload.activities)) return payload.activities;
  if (Array.isArray(payload.items)) return payload.items;
  return [];
}

function ensureViewAllLink(viewAllURL, locationLabel) {
  let footerBar = document.getElementById("js-view-all-bar");
  if (!footerBar) {
    footerBar = document.createElement("div");
    footerBar.id = "js-view-all-bar";
    footerBar.className = "view-all-bar";
    tilesSliderEl?.parentElement?.appendChild(footerBar);
  }

  const safeHref = viewAllURL && viewAllURL !== "#" ? viewAllURL : "#";
  footerBar.innerHTML = `
    <a href="${escapeHTML(safeHref)}" target="_blank" rel="noopener" class="view-all-link">
      VIEW ALL PLACES
    </a>
  `;
}

function applySlideMeta(meta, slideEl, fallbackSlug, fallbackLocation) {
  if (!meta || typeof meta !== "object") return;

  const cleanSlug = normalizeLocationSlug(meta.slug || fallbackSlug || "");
  const location = meta.location || fallbackLocation || cleanSlug;
  const title = meta.title || (location ? `Explore ${location}` : "Featured Destination");
  const description = meta.description || "";
  const readMoreText = meta.readmore || meta.read_more || (location ? `Read more about ${location}` : "Read more");
  const priceText =
    meta.priceLabel ||
    meta.price_label ||
    (Number(meta.price) > 0 ? `FROM $${Number(meta.price)} PER NIGHT` : "");
  const detailsHref = meta.view_all_url || `#activities-${encodeURIComponent(cleanSlug)}`;

  if (heroTitle && title) heroTitle.textContent = title;
  if (heroDesc && description) heroDesc.textContent = description;
  if (heroPrice && priceText) heroPrice.textContent = priceText;
  if (heroCta) {
    heroCta.textContent = "SEE DETAILS";
    heroCta.href = detailsHref;
  }
  if (heroReadMore) {
    heroReadMore.textContent = readMoreText;
    heroReadMore.href = detailsHref;
  }

  if (slideEl) {
    const captionEl = slideEl.querySelector(".overlay-text h5");
    if (captionEl && meta.imgtitle) {
      captionEl.textContent = meta.imgtitle;
    }
  }
}

function renderActivities(activities, fallbackLocation = "", viewAllURL = "", activeBase = imageServiceBase) {
  if (!tilesTrack) return;

  // Always show strictly 4 tiles per location
  const limited = Array.isArray(activities) ? activities.slice(0, MAX_TILES_PER_LOCATION) : [];

  if (limited.length === 0) {
    tilesTrack.innerHTML = `
      <div class="tiles-status empty">
        <p>No properties found for this destination right now.</p>
      </div>
    `;
    ensureViewAllLink(viewAllURL, fallbackLocation);
    return;
  }

  tilesTrack.innerHTML = limited
    .map((item) => {
      const title = item.title || item.name || "Featured Property";
      const location = item.location || fallbackLocation;
      const imageUrl = resolveAssetOrCdnUrl(
        activeBase,
        item.feature_image || item.image_url,
        "400x260",
        FALLBACK_IMG
      );
      const href = item.url || "#";
      const propType = item.property_type || "Apartment";
      const partnerName = item.partner_name || "Booking.com";
      const score = Number(item.review_score);
      const reviews = Number(item.reviews_count);
      const beds = Number(item.bedroom);
      const baths = Number(item.bathroom);
      const guests = Number(item.occupancy);
      const priceVal = Number(item.price);

      const specsParts = [];
      if (beds > 0) specsParts.push(`${beds} ${beds === 1 ? "Bedroom" : "Bedrooms"}`);
      if (baths > 0) specsParts.push(`${baths} ${baths === 1 ? "Bath" : "Baths"}`);
      if (guests > 0) specsParts.push(`${guests} Guests`);
      const specsText = specsParts.join(" • ");

      const amenities = Array.isArray(item.top_amenities) ? item.top_amenities.slice(0, 2) : [];
      const amenitiesHTML =
        amenities.length > 0
          ? `<div class="tile-amenities">${amenities
              .map((a) => `<span class="amenity-pill">${escapeHTML(a)}</span>`)
              .join("")}<span class="amenity-pill more-pill">…</span></div>`
          : "";

      const ratingHTML =
        Number.isFinite(score) && score > 0
          ? `<div class="tile-rating">
               <span class="score-badge">${score.toFixed(1)}</span>
               <span class="score-label">Exceptional</span>
               ${reviews > 0 ? `<span class="review-count">(${reviews} Reviews)</span>` : ""}
             </div>`
          : "";

      const priceHTML =
        Number.isFinite(priceVal) && priceVal > 0
          ? `<div class="tile-price-block">
               <p class="tile-price">$${priceVal.toFixed(0)} <span>/ night</span></p>
               <p class="tile-total">7 nights - $${(priceVal * 7).toFixed(0)}</p>
             </div>`
          : `<div class="tile-price-block"></div>`;

      return `
        <article class="property-tile" data-slider-slide>
          <a href="${escapeHTML(href)}" class="tile-link" target="_blank" rel="noopener">
            <div class="tile-img-wrap">
              <img
                src="${escapeHTML(imageUrl)}"
                alt="${escapeHTML(title)}"
                loading="lazy"
                onerror="this.onerror=null;this.src='${FALLBACK_IMG}';" />
              <span class="tile-heart" aria-hidden="true">&#9825;</span>
            </div>
            <div class="tile-body">
              <span class="tile-type">${escapeHTML(propType)}</span>
              <h3 class="tile-title">${escapeHTML(title)}</h3>
              <span class="tile-location">${escapeHTML(location)}</span>
              ${ratingHTML}
              ${specsText ? `<p class="tile-specs">${escapeHTML(specsText)}</p>` : ""}
              ${amenitiesHTML}
              <div class="tile-footer">
                ${priceHTML}
                <div class="tile-deal">
                  <span class="partner-label">${escapeHTML(partnerName)}</span>
                  <span class="view-deal-btn">VIEW DEAL</span>
                </div>
              </div>
            </div>
          </a>
        </article>
      `;
    })
    .join("");

  ensureViewAllLink(viewAllURL, fallbackLocation);

  if (mobileTilesSlider) {
    mobileTilesSlider.destroy();
  }
  mobileTilesSlider = createSlider(tilesSliderEl, { wrap: true });
}

async function loadDestinationAndActivities(slug, locationLabel = "", activeSlide = null) {
  const cacheKey = normalizeLocationSlug(slug);
  if (!cacheKey) return;

  if (destinationCache.has(cacheKey)) {
    const cached = destinationCache.get(cacheKey);
    const loc = cached.location || locationLabel;
    const base = cached.imageServiceUrl || imageServiceBase;
    applySlideMeta({ ...cached.slideMeta, view_all_url: cached.viewAllURL }, activeSlide, cacheKey, loc);
    renderActivities(cached.activities, loc, cached.viewAllURL, base);
    return;
  }

  if (activeFetchController) {
    activeFetchController.abort();
  }
  activeFetchController = new AbortController();

  renderShimmer();

  try {
    const endpoint = `/api/v1/destination-properties/${encodeURIComponent(cacheKey)}`;
    const response = await fetch(endpoint, {
      method: "GET",
      headers: {
        "X-Requested-With": "XMLHttpRequest",
        Accept: "application/json",
      },
      signal: activeFetchController.signal,
    });

    const payload = await response.json().catch(() => ({}));
    if (!response.ok) {
      renderError(payload.error || payload.message || "Unable to load destination properties.");
      return;
    }

    const activities = extractActivities(payload);
    const destinationData = payload.destination || null;
    const resolvedLocation = destinationData?.location || payload.location || locationLabel;
    const viewAllURL = payload.view_all_url || destinationData?.view_all_url || "";
    const resolvedImageBase = (payload.image_service_url || imageServiceBase).trim().replace(/\/+$/, "");
    const slideMeta = activeSlide ? { ...activeSlide.dataset, slug: cacheKey } : { slug: cacheKey };

    destinationCache.set(cacheKey, {
      slideMeta,
      activities,
      location: resolvedLocation,
      viewAllURL,
      imageServiceUrl: resolvedImageBase,
    });

    applySlideMeta({ ...slideMeta, view_all_url: viewAllURL }, activeSlide, cacheKey, resolvedLocation);
    renderActivities(activities, resolvedLocation, viewAllURL, resolvedImageBase);
  } catch (err) {
    if (err.name === "AbortError") return;
    renderError("Network error while loading destination properties. Please try again.");
  }
}

function scheduleDestinationLoad(slug, locationLabel = "", activeSlide = null) {
  clearTimeout(debounceTimer);
  debounceTimer = setTimeout(() => {
    loadDestinationAndActivities(slug, locationLabel, activeSlide);
  }, 250);
}

function onHeroSlideChange(activeSlide) {
  if (!activeSlide) return;
  const cleanSlug = normalizeLocationSlug(activeSlide.dataset.slug);
  applySlideMeta(activeSlide.dataset, activeSlide, cleanSlug, activeSlide.dataset.location || "");
  scheduleDestinationLoad(cleanSlug, activeSlide.dataset.location || "", activeSlide);
}

createSlider(heroSliderEl, {
  wrap: true,
  onSlideChange: (_, activeSlide) => onHeroSlideChange(activeSlide),
});

const initialSlide = heroSliderEl?.querySelector("[data-slider-slide]");
if (initialSlide?.dataset.slug) {
  const initialSlug = normalizeLocationSlug(initialSlide.dataset.slug);
  applySlideMeta(initialSlide.dataset, initialSlide, initialSlug, initialSlide.dataset.location || "");
  loadDestinationAndActivities(initialSlug, initialSlide.dataset.location || "", initialSlide);
}