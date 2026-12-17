import { createSlider } from "./slider.js";

const featureArea = document.getElementById("js-feature-area");
const apiKey = featureArea?.dataset.apiKey || "";
const imageServiceBase = (featureArea?.dataset.imageServiceUrl || "").trim().replace(/\/+$/, "");

const heroTitle = document.getElementById("js-hero-title");
const heroDesc = document.getElementById("js-hero-desc");
const heroPrice = document.getElementById("js-hero-price");
const heroCta = document.getElementById("js-hero-cta");
const heroReadMore = document.getElementById("js-hero-readmore");

const tilesSliderEl = document.getElementById("js-tiles-slider");
const tilesTrack = document.getElementById("js-tiles-track");

const FALLBACK_IMG =
  "data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='600' height='360' viewBox='0 0 600 360'%3E%3Crect width='600' height='360' fill='%230e4756'/%3E%3Ctext x='50%25' y='50%25' dominant-baseline='middle' text-anchor='middle' fill='%23ffffff' font-family='sans-serif' font-size='20'%3EVacation Stay%3C/text%3E%3C/svg%3E";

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

function buildImageServiceUrl(baseUrl, featureImage, size = "400x260", fallback = FALLBACK_IMG) {
  const base = String(baseUrl || "").trim().replace(/\/+$/, "");
  const img = String(featureImage || "").trim().replace(/^\/+/, "");
  const sz = String(size || "400x260").trim().replace(/^\/+|\/+$/g, "");

  if (!base || !img) return fallback;
  if (img.startsWith("http://") || img.startsWith("https://")) return img;
  if (img.length > 260) return fallback;

  if (img.toLowerCase().endsWith("jpg")) {
    return `${base}/${sz}/${img}`;
  }
  return `${base}/jpg/${sz}/${img}`;
}

function renderShimmer() {
  if (!tilesTrack) return;
  tilesTrack.innerHTML = Array.from({ length: 4 })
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
  const label = locationLabel ? `VIEW ALL PLACES IN ${locationLabel.toUpperCase()}` : "VIEW ALL PLACES";
  footerBar.innerHTML = `
    <a href="${escapeHTML(safeHref)}" target="_blank" rel="noopener" class="view-all-link">
      ${escapeHTML(label)}
    </a>
  `;
}

function applyHeroFromAPI(dest, slideEl, fallbackSlug, fallbackLocation, activeBase = imageServiceBase) {
  if (!dest || typeof dest !== "object") return;

  const location = dest.location || fallbackLocation || "";
  const title = dest.title || (location ? `Explore ${location}` : "Featured Destination");
  const description = dest.description || "";
  const anchorSlug = normalizeLocationSlug(dest.slug || fallbackSlug || "");
  const priceNum = Number(dest.price_from);
  const detailsHref = dest.view_all_url || `#activities-${encodeURIComponent(anchorSlug)}`;

  if (heroTitle) heroTitle.textContent = title;
  if (heroDesc) heroDesc.textContent = description;
  if (heroPrice) {
    heroPrice.textContent = Number.isFinite(priceNum) && priceNum > 0 ? `from $${priceNum} per night` : "";
  }
  if (heroCta) {
    heroCta.textContent = "See Details";
    heroCta.href = detailsHref;
  }
  if (heroReadMore) {
    heroReadMore.textContent = `Read more about ${location || "this destination"}`;
    heroReadMore.href = detailsHref;
  }

  if (slideEl) {
    const imgEl = slideEl.querySelector("img");
    if (imgEl) {
      imgEl.onerror = () => {
        imgEl.onerror = null;
        imgEl.src = FALLBACK_IMG;
      };
      imgEl.src = buildImageServiceUrl(activeBase, dest.image_url, "1920x775", FALLBACK_IMG);
      imgEl.alt = `Vacation Rentals in ${location}`;
    }
    const captionEl = slideEl.querySelector(".overlay-text h5");
    if (captionEl && dest.caption) {
      captionEl.textContent = dest.caption;
    }
  }
}

function renderActivities(activities, fallbackLocation = "", viewAllURL = "", activeBase = imageServiceBase) {
  if (!tilesTrack) return;

  if (!Array.isArray(activities) || activities.length === 0) {
    tilesTrack.innerHTML = `
      <div class="tiles-status empty">
        <p>No properties found for this destination right now.</p>
      </div>
    `;
    ensureViewAllLink(viewAllURL, fallbackLocation);
    return;
  }

  tilesTrack.innerHTML = activities
    .map((item) => {
      const title = item.title || item.name || "Featured Property";
      const location = item.location || fallbackLocation;
      const imageUrl = buildImageServiceUrl(
        activeBase,
        item.feature_image || item.image_url,
        "400x260",
        FALLBACK_IMG
      );
      const href = item.url || "#";
      const propType = item.property_type || "Vacation Rental";
      const partnerName = item.partner_name || "Partner";
      const score = Number(item.review_score);
      const reviews = Number(item.reviews_count);
      const beds = Number(item.bedroom);
      const baths = Number(item.bathroom);
      const guests = Number(item.occupancy);
      const priceVal = Number(item.price);

      const specsParts = [];
      if (beds > 0) specsParts.push(`${beds} ${beds === 1 ? "Bedroom" : "Bedrooms"}`);
      if (baths > 0) specsParts.push(`${baths} ${baths === 1 ? "Bathroom" : "Bathrooms"}`);
      if (guests > 0) specsParts.push(`${guests} Guests`);
      const specsText = specsParts.join(" • ");

      const amenities = Array.isArray(item.top_amenities) ? item.top_amenities.slice(0, 3) : [];
      const amenitiesHTML =
        amenities.length > 0
          ? `<div class="tile-amenities">${amenities
              .map((a) => `<span class="amenity-pill">${escapeHTML(a)}</span>`)
              .join("")}</div>`
          : "";

      const ratingHTML =
        Number.isFinite(score) && score > 0
          ? `<div class="tile-rating"><span class="score-badge">${score.toFixed(1)}</span> ${
              reviews > 0 ? `<span class="review-count">(${reviews} reviews)</span>` : ""
            }</div>`
          : "";

      const priceHTML =
        Number.isFinite(priceVal) && priceVal > 0
          ? `<div class="tile-price-block">
               <p class="tile-price">$${priceVal.toFixed(0)} <span>/ night</span></p>
               <p class="tile-total">7 nights • $${(priceVal * 7).toFixed(0)}</p>
             </div>`
          : "";

      return `
        <article class="property-tile" data-slider-slide>
          <a href="${escapeHTML(href)}" class="tile-link" target="_blank" rel="noopener">
            <img
              src="${escapeHTML(imageUrl)}"
              alt="${escapeHTML(title)}"
              loading="lazy"
              onerror="this.onerror=null;this.src='${FALLBACK_IMG}';" />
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
    if (cached.destination) {
      applyHeroFromAPI(cached.destination, activeSlide, cacheKey, loc, base);
    }
    renderActivities(cached.activities, loc, cached.viewAllURL, base);
    return;
  }

  if (activeFetchController) {
    activeFetchController.abort();
  }
  activeFetchController = new AbortController();

  renderShimmer();

  try {
    const endpoint = `/api/v1/get-activities/${encodeURIComponent(cacheKey)}`;
    const response = await fetch(endpoint, {
      method: "GET",
      headers: {
        "X-Api-Key": apiKey,
        Accept: "application/json",
      },
      signal: activeFetchController.signal,
    });

    const payload = await response.json().catch(() => ({}));
    if (!response.ok) {
      renderError(payload.error || payload.message || "Unable to load destination data.");
      return;
    }

    const activities = extractActivities(payload);
    const destinationData = payload.destination || null;
    const resolvedLocation = destinationData?.location || payload.location || locationLabel;
    const viewAllURL = payload.view_all_url || destinationData?.view_all_url || "";
    const resolvedImageBase = (payload.image_service_url || imageServiceBase).trim().replace(/\/+$/, "");

    destinationCache.set(cacheKey, {
      destination: destinationData,
      activities,
      location: resolvedLocation,
      viewAllURL,
      imageServiceUrl: resolvedImageBase,
    });

    if (destinationData) {
      applyHeroFromAPI(destinationData, activeSlide, cacheKey, resolvedLocation, resolvedImageBase);
    }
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
  const { slug, title, description, location, price } = activeSlide.dataset;
  const cleanSlug = normalizeLocationSlug(slug);

  if (heroTitle && title) heroTitle.textContent = title;
  if (heroDesc && description) heroDesc.textContent = description;
  if (heroPrice) {
    heroPrice.textContent = price && Number(price) > 0 ? `from $${price} per night` : "";
  }
  if (heroCta) {
    heroCta.href = `#activities-${encodeURIComponent(cleanSlug)}`;
  }
  if (heroReadMore) {
    heroReadMore.textContent = `Read more about ${location || "this destination"}`;
    heroReadMore.href = `#activities-${encodeURIComponent(cleanSlug)}`;
  }

  scheduleDestinationLoad(cleanSlug, location || "", activeSlide);
}

const heroSliderEl = document.getElementById("js-hero-slider");
createSlider(heroSliderEl, {
  wrap: true,
  onSlideChange: (_, activeSlide) => onHeroSlideChange(activeSlide),
});

const initialSlide = heroSliderEl?.querySelector("[data-slider-slide]");
if (initialSlide?.dataset.slug) {
  loadDestinationAndActivities(initialSlide.dataset.slug, initialSlide.dataset.location || "", initialSlide);
}