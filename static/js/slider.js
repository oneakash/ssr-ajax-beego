export function createSlider(rootEl, options = {}) {
  if (!rootEl) return null;

  const {
    wrap = true,
    swipeThreshold = 40,
    onSlideChange = null,
  } = options;

  const track = rootEl.querySelector("[data-slider-track]");
  const prevBtn = rootEl.querySelector("[data-slider-prev]");
  const nextBtn = rootEl.querySelector("[data-slider-next]");
  const dotsContainer = rootEl.querySelector("[data-slider-dots]");

  let slides = Array.from(track ? track.querySelectorAll("[data-slider-slide]") : []);
  let currentIndex = 0;
  let touchStartX = 0;
  let touchDeltaX = 0;
  let isDragging = false;

  const abortController = new AbortController();
  const { signal } = abortController;

  function renderDots() {
    if (!dotsContainer) return;
    dotsContainer.innerHTML = slides
      .map(
        (_, idx) =>
          `<button type="button" class="dot ${idx === currentIndex ? "is-active" : ""}" data-slider-dot="${idx}" aria-label="Slide ${idx + 1}"></button>`
      )
      .join("");
  }

  function updateUI(triggerCallback = true) {
    if (!track || slides.length === 0) return;

    track.style.transform = `translate3d(-${currentIndex * 100}%, 0, 0)`;

    slides.forEach((slide, idx) => {
      slide.classList.toggle("is-active", idx === currentIndex);
      slide.setAttribute("aria-hidden", idx !== currentIndex ? "true" : "false");
    });

    if (dotsContainer) {
      dotsContainer.querySelectorAll("[data-slider-dot]").forEach((dot, idx) => {
        dot.classList.toggle("is-active", idx === currentIndex);
      });
    }

    if (!wrap) {
      if (prevBtn) prevBtn.disabled = currentIndex === 0;
      if (nextBtn) nextBtn.disabled = currentIndex === slides.length - 1;
    }

    if (triggerCallback && typeof onSlideChange === "function") {
      onSlideChange(currentIndex, slides[currentIndex]);
    }
  }

  function goTo(targetIndex, triggerCallback = true) {
    const total = slides.length;
    if (total === 0) return;

    if (wrap) {
      currentIndex = ((targetIndex % total) + total) % total;
    } else {
      currentIndex = Math.max(0, Math.min(targetIndex, total - 1));
    }
    updateUI(triggerCallback);
  }

  prevBtn?.addEventListener("click", () => goTo(currentIndex - 1), { signal });
  nextBtn?.addEventListener("click", () => goTo(currentIndex + 1), { signal });

  dotsContainer?.addEventListener(
    "click",
    (e) => {
      const dot = e.target.closest("[data-slider-dot]");
      if (!dot) return;
      const idx = Number(dot.dataset.sliderDot);
      if (!Number.isNaN(idx)) goTo(idx);
    },
    { signal }
  );

  track?.addEventListener(
    "pointerdown",
    (e) => {
      if (slides.length <= 1) return;
      isDragging = true;
      touchStartX = e.clientX;
      touchDeltaX = 0;
    },
    { signal }
  );

  window.addEventListener(
    "pointermove",
    (e) => {
      if (!isDragging) return;
      touchDeltaX = e.clientX - touchStartX;
    },
    { signal }
  );

  window.addEventListener(
    "pointerup",
    () => {
      if (!isDragging) return;
      isDragging = false;
      if (Math.abs(touchDeltaX) >= swipeThreshold) {
        goTo(touchDeltaX < 0 ? currentIndex + 1 : currentIndex - 1);
      }
      touchDeltaX = 0;
    },
    { signal }
  );

  renderDots();
  updateUI(false);

  return {
    goTo,
    destroy: () => abortController.abort(),
  };
}