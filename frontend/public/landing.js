(() => {
  // 0. Draggable colorful sticky notes (works even with reduced motion)
  const draggables = Array.from(document.querySelectorAll('[data-draggable]'));
  let topZ = 20;

  for (const note of draggables) {
    let dx = 0;
    let dy = 0;
    let startX = 0;
    let startY = 0;
    let startDx = 0;
    let startDy = 0;
    let dragging = false;

    const applyPos = () => {
      note.style.setProperty('--dx', `${dx.toFixed(1)}px`);
      note.style.setProperty('--dy', `${dy.toFixed(1)}px`);
    };

    note.addEventListener('pointerdown', (e) => {
      if (e.button !== 0 && e.pointerType === 'mouse') return;
      dragging = true;
      startX = e.pageX;
      startY = e.pageY;
      startDx = dx;
      startDy = dy;
      topZ += 1;
      note.style.zIndex = String(topZ);
      note.classList.add('is-dragging');
      if (note.setPointerCapture) {
        try {
          note.setPointerCapture(e.pointerId);
        } catch {
          // ignore if capture is unsupported
        }
      }
      e.preventDefault();
    });

    note.addEventListener('pointermove', (e) => {
      if (!dragging) return;
      dx = startDx + (e.pageX - startX);
      dy = startDy + (e.pageY - startY);
      applyPos();
    });

    const endDrag = (e) => {
      if (!dragging) return;
      dragging = false;
      note.classList.remove('is-dragging');
      if (note.releasePointerCapture && e && typeof e.pointerId === 'number') {
        try {
          note.releasePointerCapture(e.pointerId);
        } catch {
          // ignore
        }
      }
    };

    note.addEventListener('pointerup', endDrag);
    note.addEventListener('pointercancel', endDrag);

    // Double-click resets the sticky note to its original spot
    note.addEventListener('dblclick', () => {
      dx = 0;
      dy = 0;
      applyPos();
    });
  }

  const prefersReduced = window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  if (prefersReduced) return;

  document.documentElement.classList.add('has-motion');

  // 1. Top scroll progress bar + layered scroll parallax (rAF-throttled)
  const progressBar = document.querySelector('.scroll-progress');
  const parallaxNodes = Array.from(document.querySelectorAll('[data-parallax]'));
  const stageLeft = document.querySelector('.stage-win.side-left');
  const stageRight = document.querySelector('.stage-win.side-right');
  const stageCenter = document.querySelector('.stage-win.center-main');
  const heroEl = document.querySelector('.hero');

  let ticking = false;

  const updateScroll = () => {
    ticking = false;
    const scrollY = window.scrollY || window.pageYOffset || 0;
    const maxScroll = Math.max(1, document.documentElement.scrollHeight - window.innerHeight);
    const ratio = Math.min(1, Math.max(0, scrollY / maxScroll));

    if (progressBar) {
      progressBar.style.transform = `scaleX(${ratio.toFixed(4)})`;
    }

    for (const el of parallaxNodes) {
      if (el.classList.contains('is-dragging')) continue;
      const speed = Number.parseFloat(el.getAttribute('data-parallax') || '0');
      const rect = el.getBoundingClientRect();
      const centerOffset = rect.top + rect.height * 0.5 - window.innerHeight * 0.5;
      const shift = Math.max(-24, Math.min(24, centerOffset * speed));
      el.style.setProperty('--py', `${shift.toFixed(1)}px`);
    }

    if (heroEl && window.innerWidth >= 980) {
      const heroProgress = Math.min(1.2, Math.max(0, scrollY / Math.max(420, heroEl.offsetHeight * 0.7)));
      if (stageRight) {
        stageRight.style.setProperty('--sx', `${(heroProgress * 22).toFixed(1)}px`);
        stageRight.style.setProperty('--sy', `${(heroProgress * -26).toFixed(1)}px`);
        stageRight.style.setProperty('--sr', `${(1.8 + heroProgress * 2.4).toFixed(2)}deg`);
      }
      if (stageLeft) {
        stageLeft.style.setProperty('--sx', `${(heroProgress * -22).toFixed(1)}px`);
        stageLeft.style.setProperty('--sy', `${(heroProgress * -26).toFixed(1)}px`);
        stageLeft.style.setProperty('--sr', `${(-1.8 - heroProgress * 2.4).toFixed(2)}deg`);
      }
      if (stageCenter) {
        stageCenter.style.setProperty('--sy', `${(heroProgress * -12).toFixed(1)}px`);
      }
    }
  };

  const onScroll = () => {
    if (!ticking) {
      ticking = true;
      window.requestAnimationFrame(updateScroll);
    }
  };

  window.addEventListener('scroll', onScroll, {passive: true});
  window.addEventListener('resize', onScroll, {passive: true});
  updateScroll();

  // 2. Springy IntersectionObserver scroll reveals
  const revealNodes = Array.from(document.querySelectorAll('[data-reveal]'));
  if ('IntersectionObserver' in window) {
    const io = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) {
            entry.target.classList.add('is-visible');
            io.unobserve(entry.target);
          }
        }
      },
      {threshold: 0.12, rootMargin: '0px 0px -40px 0px'}
    );
    for (const el of revealNodes) {
      io.observe(el);
    }
  } else {
    for (const el of revealNodes) {
      el.classList.add('is-visible');
    }
  }

  // 3. Gentle interactive tilt on pointer move for bento & hero showcase cards
  const tiltNodes = Array.from(document.querySelectorAll('[data-tilt]'));
  for (const el of tiltNodes) {
    el.addEventListener('pointermove', (e) => {
      if (e.pointerType !== 'mouse') return;
      const rect = el.getBoundingClientRect();
      const x = (e.clientX - rect.left) / rect.width - 0.5;
      const y = (e.clientY - rect.top) / rect.height - 0.5;
      el.style.setProperty('--rx', `${(-y * 4.5).toFixed(2)}deg`);
      el.style.setProperty('--ry', `${(x * 4.5).toFixed(2)}deg`);
    });
    el.addEventListener('pointerleave', () => {
      el.style.setProperty('--rx', '0deg');
      el.style.setProperty('--ry', '0deg');
    });
  }

  // 4. Playful cycling goal phrases in the "Start from anywhere" card
  const typedEl = document.getElementById('typed-goal');
  if (typedEl) {
    const phrases = [
      'می‌خوام انگلیسی رو تا سطح B2 برسونم و روان صحبت کنم',
      'می‌خوام برای آیلتس ۷.۵ برنامهٔ روزانه داشته باشم',
      'می‌خوام کتاب Atomic Habits رو با ترجمه و یادداشت بخونم',
      'می‌خوام لغت‌ها و اصطلاحات مکالمهٔ روزمره رو یاد بگیرم'
    ];
    let pIdx = 0;
    let cIdx = phrases[0].length;
    let deleting = false;
    let pause = 2200;

    const step = () => {
      const current = phrases[pIdx];
      if (!deleting) {
        if (cIdx < current.length) {
          cIdx += 1;
          typedEl.textContent = current.slice(0, cIdx);
          window.setTimeout(step, 46);
        } else {
          deleting = true;
          window.setTimeout(step, pause);
        }
      } else if (cIdx > 0) {
        cIdx -= 1;
        typedEl.textContent = current.slice(0, cIdx);
        window.setTimeout(step, 24);
      } else {
        deleting = false;
        pIdx = (pIdx + 1) % phrases.length;
        window.setTimeout(step, 340);
      }
    };

    window.setTimeout(() => {
      deleting = true;
      step();
    }, 2600);
  }
})();
