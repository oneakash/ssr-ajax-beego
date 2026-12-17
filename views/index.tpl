<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>{{.PageTitle}}</title>
  <link rel="icon" href="data:," />
  <link rel="stylesheet" href="/static/css/feature.css" />
</head>
<body>
  <section class="feature-destination-area">
    <div class="custom-container">
      <h2 id="best-rentbyowner-vacation-destinations" class="common-title">
        Best Rent By Owner Vacation Home Destinations
      </h2>
    </div>
  </section>

  <section
    class="feature-area"
    id="js-feature-area"
    data-api-key="{{.APIKey}}"
    data-image-service-url="{{.ImageServiceUrl}}">
    <div class="feature-area-top">
      <div class="content-area custom-container">
        <div class="content-section">
          <div class="section__item section__item--start">
            <h3 class="title" id="js-hero-title">{{.InitialDest.Title}}</h3>
          </div>

          <div class="section__item section__item--end">
            <div class="description" id="js-hero-desc">{{.InitialDest.Description}}</div>
            <div class="read-more">
              <a
                target="_blank"
                rel="noopener"
                class="read-more-link"
                href="#activities-{{.InitialDest.Slug}}"
                id="js-hero-readmore">
                {{if .InitialDest.ReadMore}}{{.InitialDest.ReadMore}}{{else}}Read more about {{.InitialDest.Location}}{{end}}
              </a>
            </div>

            <div class="hero-price-row">
              <h5 class="rate" id="js-hero-price">
                {{if .InitialDest.PriceLabel}}{{.InitialDest.PriceLabel}}{{else if .InitialDest.PriceFrom}}from ${{.InitialDest.PriceFrom}} per night{{end}}
              </h5>
              <a
                target="_blank"
                rel="noopener"
                class="see-details-btn"
                href="#activities-{{.InitialDest.Slug}}"
                id="js-hero-cta">
                See Details
              </a>
            </div>
          </div>
        </div>
      </div>

      <div class="custom-container">
        <div class="full-screen-image-area" id="js-hero-slider">
          <div class="arrow-area">
            <button type="button" class="arrows prev" data-slider-prev aria-label="Previous destination">&#8249;</button>
            <span class="separator" aria-hidden="true"></span>
            <button type="button" class="arrows next" data-slider-next aria-label="Next destination">&#8250;</button>
          </div>

          <div class="slide-area">
            <div class="slides" data-slider-track>
              {{range $idx, $dest := $.Destinations}}
              <article
                class="carousel--item"
                data-slider-slide
                data-slug="{{$dest.Slug}}"
                data-title="{{$dest.Title}}"
                data-description="{{$dest.Description}}"
                data-location="{{$dest.Location}}"
                data-readmore="{{$dest.ReadMore}}"
                data-price-label="{{$dest.PriceLabel}}"
                data-price="{{$dest.PriceFrom}}"
                data-imgurl="{{$dest.ImageURL}}"
                data-imgtitle="{{$dest.Caption}}">
                <img
                  src="{{$dest.ImageURL}}"
                  alt="{{$dest.Caption}}"
                  loading="{{if eq $idx 0}}eager{{else}}lazy{{end}}"
                  onerror="this.onerror=null;this.src='/static/img/placeholder.jpg';" />
                <div class="overlay"></div>
                {{if $dest.Caption}}
                <div class="overlay-text">
                  <h5>{{$dest.Caption}}</h5>
                </div>
                {{end}}
              </article>
              {{end}}
            </div>
          </div>

          <div class="slider-dots hero-dots" data-slider-dots>
            {{range $idx, $dest := $.Destinations}}
            <button
              type="button"
              class="dot {{if eq $idx 0}}is-active{{end}}"
              data-slider-dot="{{$idx}}"
              aria-label="Go to {{$dest.Title}}"></button>
            {{end}}
          </div>
        </div>
      </div>
    </div>

    <div class="custom-container tiles-section" aria-live="polite">
      <div class="tiles-viewport" id="js-tiles-slider">
        <div id="js-tiles-track" class="tiles-grid" data-slider-track>
          <div class="tile-skeleton"></div>
          <div class="tile-skeleton"></div>
          <div class="tile-skeleton"></div>
          <div class="tile-skeleton"></div>
        </div>

        <button type="button" class="tile-arrow prev mobile-only" data-slider-prev aria-label="Previous property">&#8249;</button>
        <button type="button" class="tile-arrow next mobile-only" data-slider-next aria-label="Next property">&#8250;</button>
        <div class="slider-dots mobile-only" data-slider-dots></div>
      </div>
    </div>
  </section>

  <section class="popular-destinations-ssr">
    <div class="custom-container">
      <h2>Popular Destinations</h2>
      <ul class="popular-list">
        {{range $.Destinations}}
        <li>
          <a href="#activities-{{.Slug}}">
            <strong>{{.Location}}</strong> — {{.Caption}}
          </a>
        </li>
        {{end}}
      </ul>
    </div>
  </section>

  <script type="module" src="/static/js/app.js"></script>
</body>
</html>