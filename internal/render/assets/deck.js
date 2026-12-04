(() => {
  'use strict';

  const slides = Array.from(document.querySelectorAll('.slide'));
  const counter = document.querySelector('.page-number');
  if (slides.length === 0) return;

  const root = document.documentElement;
  const HEIGHT = 1080;
  const WIDTH = parseFloat(getComputedStyle(root).getPropertyValue('--slide-width')) || 1920;
  const MIN_SCALE = 0.6;

  let current = -1;
  let digits = '';

  // Scale the page to the window.
  function rescale() {
    const scale = Math.min(window.innerWidth / WIDTH, window.innerHeight / HEIGHT);
    root.style.setProperty('--scale', String(scale));
  }

  // Shrink the content of a page that does not fit (down to 60%).
  function fit(slide) {
    const inner = slide.querySelector('.slide-inner');
    if (!inner) return;
    inner.style.transform = '';
    inner.style.width = '';
    inner.style.height = '';

    slide.querySelectorAll('pre').forEach((pre) => {
      pre.style.fontSize = '';
      const base = parseFloat(getComputedStyle(pre).fontSize);
      let k = 1;
      while (pre.scrollWidth > pre.clientWidth + 1 && k > MIN_SCALE + 1e-9) {
        k = Math.round((k - 0.05) * 100) / 100;
        pre.style.fontSize = base * k + 'px';
      }
    });

    let k = 1;
    const overflows = () =>
      inner.scrollHeight > inner.clientHeight + 1 || inner.scrollWidth > inner.clientWidth + 1;
    while (overflows() && k > MIN_SCALE + 1e-9) {
      k = Math.round((k - 0.05) * 100) / 100;
      inner.style.transform = 'scale(' + k + ')';
      inner.style.width = 100 / k + '%';
      inner.style.height = 100 / k + '%';
    }
  }

  function show(index) {
    const i = Math.max(0, Math.min(slides.length - 1, index));
    if (i !== current) {
      if (current >= 0) slides[current].classList.remove('current');
      current = i;
      slides[i].classList.add('current');
      if (counter) counter.textContent = i + 1 + ' / ' + slides.length;
      const hash = '#' + (i + 1);
      if (location.hash !== hash) history.replaceState(null, '', hash);
    }
    fit(slides[i]);
  }

  // Move forward or backward, passing over pages marked skip.
  function step(delta) {
    let i = current + delta;
    while (i >= 0 && i < slides.length && slides[i].hasAttribute('data-skip')) i += delta;
    if (i >= 0 && i < slides.length) show(i);
  }

  function fromHash() {
    const n = parseInt(location.hash.slice(1), 10);
    return Number.isInteger(n) && n >= 1 && n <= slides.length ? n - 1 : -1;
  }

  function toggleFullscreen() {
    if (document.fullscreenElement) {
      document.exitFullscreen();
    } else if (root.requestFullscreen) {
      root.requestFullscreen();
    }
  }

  document.addEventListener('keydown', (e) => {
    if (e.ctrlKey || e.metaKey || e.altKey) return;

    if (/^[0-9]$/.test(e.key)) {
      digits += e.key;
      return;
    }
    if (e.key === 'Enter' && digits !== '') {
      show(parseInt(digits, 10) - 1);
      digits = '';
      e.preventDefault();
      return;
    }
    digits = '';

    switch (e.key) {
      case 'ArrowRight':
      case 'ArrowDown':
      case 'PageDown':
      case 'Enter':
      case 'l':
      case 'j':
        step(1);
        break;
      case ' ':
        step(e.shiftKey ? -1 : 1);
        break;
      case 'ArrowLeft':
      case 'ArrowUp':
      case 'PageUp':
      case 'h':
      case 'k':
        step(-1);
        break;
      case 'Home':
        show(0);
        break;
      case 'End':
        show(slides.length - 1);
        break;
      case 'f':
        toggleFullscreen();
        break;
      default:
        return;
    }
    e.preventDefault();
  });

  document.addEventListener('click', (e) => {
    if (e.target.closest('a, button, input, select, textarea, video, audio, summary')) return;
    if (String(window.getSelection()) !== '') return;
    step(e.clientX < window.innerWidth / 2 ? -1 : 1);
  });

  let touch = null;
  document.addEventListener('touchstart', (e) => {
    const t = e.changedTouches[0];
    touch = { x: t.clientX, y: t.clientY };
  }, { passive: true });
  document.addEventListener('touchend', (e) => {
    if (!touch) return;
    const t = e.changedTouches[0];
    const dx = t.clientX - touch.x;
    const dy = t.clientY - touch.y;
    touch = null;
    if (Math.abs(dx) > 50 && Math.abs(dx) > Math.abs(dy)) step(dx < 0 ? 1 : -1);
  }, { passive: true });

  window.addEventListener('hashchange', () => {
    const i = fromHash();
    if (i >= 0) show(i);
  });

  window.addEventListener('resize', () => {
    rescale();
    fit(slides[current]);
  });

  // Images and fonts change the size of the content once they load.
  window.addEventListener('load', () => fit(slides[current]));

  // Every page is printed, one per sheet.
  window.addEventListener('beforeprint', () => {
    slides.forEach((s) => {
      s.classList.add('current');
      fit(s);
    });
  });
  window.addEventListener('afterprint', () => {
    slides.forEach((s, i) => {
      if (i !== current) s.classList.remove('current');
    });
  });

  rescale();
  let start = fromHash();
  if (start < 0) {
    start = slides.findIndex((s) => !s.hasAttribute('data-skip'));
    if (start < 0) start = 0;
  }
  show(start);
})();
