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
const heroTrack = heroSliderEl?.querySelector("[data-slider-track]");
const heroDots = heroSliderEl?.querySelector("[data-slider-dots]");

const tilesSliderEl = document.getElementById("js-tiles-slider");
const tilesTrack = document.getElementById("js-tiles-track");

const FALLBACK_IMG =
  "data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='600' height='360' viewBox='0 0 600 360'%3E%3Crect width='600' height='360' fill='%230e4756'/%3E%3Ctext x='50%25' y='50%25' dominant-baseline='middle' text-anchor='middle' fill='%23ffffff' font-family='sans-serif' font-size='20'%3EVacation Stay%3C/text%3E%3C/svg%3E";

const destinationCache = new Map();
const seedMetaBySlug = new Map();
let debounceTimer = null;
let activeFetchController = null;
let mobileTilesSlider = null;
let heroSliderInstance = null;

function escapeHTML(str) {
  return String(str ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;");
}

function shuffleArray(items) {
  const arr = [...items];
  for (let i = arr.length - 1; i > 0; i -= 1) {
    const j = Math.floor(Math.random() * (i + 1));
    [arr[i], arr[j]] = [arr[j], arr[i]];
  }
  return arr;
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

function applySeedOrHeroData(meta, slideEl, fallbackSlug, fallbackLocation, activeBase = imageServiceBase) {
  if (!meta || typeof meta !== "object") return;

  const cleanSlug = normalizeLocationSlug(meta.slug || meta.locationkeyword || fallbackSlug || "");
  const location = meta.location || fallbackLocation || cleanSlug;
  const title = meta.title || meta.locationtitle || (location ? `Explore ${location}` : "Featured Destination");
  const description = meta.description || meta.locationdescription || "";
  const readMoreText = meta.readmore || meta.read_more || (location ? `Read more about ${location}` : "Read more");
  const priceText =
    meta.priceLabel ||
    meta.price_label ||
    meta.startingPriceDescription ||
    (Number(meta.price_from) > 0 ? `from $${Number(meta.price_from)} per night` : "");
  const detailsHref = meta.view_all_url || `#activities-${encodeURIComponent(cleanSlug)}`;
  const rawImg = meta.imgurl || meta.image_url || "";
  const caption = meta.imgtitle || meta.caption || "";

  if (heroTitle) heroTitle.textContent = title;
  if (heroDesc) heroDesc.textContent = description;
  if (heroPrice) heroPrice.textContent = priceText;
  if (heroCta) {
    heroCta.textContent = "See Details";
    heroCta.href = detailsHref;
  }
  if (heroReadMore) {
    heroReadMore.textContent = readMoreText;
    heroReadMore.href = detailsHref;
  }

  if (slideEl) {
    const imgEl = slideEl.querySelector("img");
    if (imgEl && rawImg) {
      imgEl.onerror = () => {
        imgEl.onerror = null;
        imgEl.src = FALLBACK_IMG;
      };
      imgEl.src = resolveAssetOrCdnUrl(activeBase, rawImg, "1920x775", FALLBACK_IMG);
      if (caption) imgEl.alt = caption;
    }
    const captionEl = slideEl.querySelector(".overlay-text h5");
    if (captionEl && caption) {
      captionEl.textContent = caption;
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
      const imageUrl = resolveAssetOrCdnUrl(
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

  const seedMeta = seedMetaBySlug.get(cacheKey) || null;
  if (seedMeta) {
    applySeedOrHeroData(seedMeta, activeSlide, cacheKey, locationLabel);
  }

  if (destinationCache.has(cacheKey)) {
    const cached = destinationCache.get(cacheKey);
    const loc = cached.location || locationLabel;
    const base = cached.imageServiceUrl || imageServiceBase;
    if (seedMeta) {
      applySeedOrHeroData({ ...seedMeta, view_all_url: cached.viewAllURL }, activeSlide, cacheKey, loc, base);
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

    if (seedMeta) {
      applySeedOrHeroData({ ...seedMeta, view_all_url: viewAllURL }, activeSlide, cacheKey, resolvedLocation, resolvedImageBase);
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
  const { slug, title, description, location, readmore, priceLabel, imgurl, imgtitle } = activeSlide.dataset;
  const cleanSlug = normalizeLocationSlug(slug);

  applySeedOrHeroData(
    {
      slug: cleanSlug,
      title,
      description,
      location,
      readmore,
      priceLabel,
      imgurl,
      imgtitle,
    },
    activeSlide,
    cleanSlug,
    location || ""
  );

  scheduleDestinationLoad(cleanSlug, location || "", activeSlide);
}

function rebuildHeroSlidesFromSeeds(shuffledSeeds) {
  if (!heroTrack || !Array.isArray(shuffledSeeds) || shuffledSeeds.length === 0) return;

  heroTrack.innerHTML = shuffledSeeds
    .map((item, idx) => {
      const slug = normalizeLocationSlug(item.locationkeyword);
      const locLabel = (item.readmore || "").replace(/^Read more about\s+/i, "") || slug;
      const imgSrc = resolveAssetOrCdnUrl(imageServiceBase, item.imgurl, "1920x775", FALLBACK_IMG);

      seedMetaBySlug.set(slug, {
        ...item,
        slug,
        location: locLabel,
      });

      return `
        <article
          class="carousel--item"
          data-slider-slide
          data-slug="${escapeHTML(slug)}"
          data-title="${escapeHTML(item.locationtitle)}"
          data-description="${escapeHTML(item.locationdescription)}"
          data-location="${escapeHTML(locLabel)}"
          data-readmore="${escapeHTML(item.readmore)}"
          data-price-label="${escapeHTML(item.startingPriceDescription)}"
          data-imgurl="${escapeHTML(item.imgurl)}"
          data-imgtitle="${escapeHTML(item.imgtitle)}">
          <img
            src="${escapeHTML(imgSrc)}"
            alt="${escapeHTML(item.imgtitle || locLabel)}"
            loading="${idx === 0 ? "eager" : "lazy"}"
            onerror="this.onerror=null;this.src='${FALLBACK_IMG}';" />
          <div class="overlay"></div>
          ${
            item.imgtitle
              ? `<div class="overlay-text"><h5>${escapeHTML(item.imgtitle)}</h5></div>`
              : ""
          }
        </article>
      `;
    })
    .join("");

  if (heroDots) {
    heroDots.innerHTML = shuffledSeeds
      .map(
        (item, idx) =>
          `<button type="button" class="dot ${idx === 0 ? "is-active" : ""}" data-slider-dot="${idx}" aria-label="Go to ${escapeHTML(item.locationtitle || item.locationkeyword)}"></button>`
      )
      .join("");
  }
}

async function initInitialShuffledUI() {
  try {
    const res = await fetch("/static/location_destinations.json", { cache: "no-store" });
    if (res.ok) {
      const jsonData = await res.json();
      if (Array.isArray(jsonData) && jsonData.length > 0) {
        const shuffled = shuffleArray(jsonData);
        rebuildHeroSlidesFromSeeds(shuffled);
      }
    }
  } catch (_) {
    // Fall back to server-shuffled DOM slides if JSON fetch is skipped or offline
  }

  if (seedMetaBySlug.size === 0 && heroTrack) {
    heroTrack.querySelectorAll("[data-slider-slide]").forEach((slideEl) => {
      const slug = normalizeLocationSlug(slideEl.dataset.slug);
      if (slug) {
        seedMetaBySlug.set(slug, {
          slug,
          locationkeyword: slug,
          locationtitle: slideEl.dataset.title,
          locationdescription: slideEl.dataset.description,
          location: slideEl.dataset.location,
          readmore: slideEl.dataset.readmore,
          startingPriceDescription: slideEl.dataset.priceLabel,
          imgurl: slideEl.dataset.imgurl,
          imgtitle: slideEl.dataset.imgtitle,
        });
      }
    });
  }

  if (heroSliderInstance) {
    heroSliderInstance.destroy();
  }
  heroSliderInstance = createSlider(heroSliderEl, {
    wrap: true,
    onSlideChange: (_, activeSlide) => onHeroSlideChange(activeSlide),
  });

  const firstSlide = heroSliderEl?.querySelector("[data-slider-slide]");
  if (firstSlide) {
    const firstSlug = normalizeLocationSlug(firstSlide.dataset.slug);
    const firstMeta = seedMetaBySlug.get(firstSlug);
    if (firstMeta) {
      applySeedOrHeroData(firstMeta, firstSlide, firstSlug, firstMeta.location || "");
    }
    if (firstSlug) {
      loadDestinationAndActivities(firstSlug, firstSlide.dataset.location || "", firstSlide);
    }
  }
}

initInitialShuffledUI();