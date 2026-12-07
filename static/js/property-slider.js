(() => {
    'use strict';

    const sources = [1, 2, 3, 4].map(i => `/static/img/property-slider/slide-${i}.jpg`);
    const cache = new Map();
    const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)');
    const delay = ms => new Promise(resolve => setTimeout(resolve, ms));

    function preload(src) {
        if (!cache.has(src)) {
            const image = new Image();
            const ready = new Promise((resolve, reject) => {
                image.onload = () => resolve(image);
                image.onerror = () => reject(new Error(`Unable to load ${src}`));
                image.src = src;
            }).then(async image => {
                if (image.decode) await image.decode();
                return image;
            }).catch(error => {
                cache.delete(src);
                throw error;
            });
            cache.set(src, ready);
        }
        return cache.get(src);
    }

    async function transition(viewport, current, next, direction) {
        viewport.append(next);
        if (!reducedMotion.matches) {
            const options = { duration: 400, easing: 'ease-in-out', fill: 'both' };
            const outgoing = current.animate([
                { transform: 'translateX(0)' },
                { transform: `translateX(${-direction * 100}%)` }
            ], options);
            const incoming = next.animate([
                { transform: `translateX(${direction * 100}%)` },
                { transform: 'translateX(0)' }
            ], options);
            await Promise.allSettled([outgoing.finished, incoming.finished]);
            outgoing.cancel();
            incoming.cancel();
        }
        current.remove();
    }

    function initialize(card) {
        const viewport = card.querySelector('.sp-slide-viewport');
        let current = viewport?.querySelector('img');
        if (!current) return;
        const original = current;
        const previous = card.querySelector('.sp-slide-prev');
        const next = card.querySelector('.sp-slide-next');
        const loader = card.querySelector('.sp-slide-loader');
        const dots = [...card.querySelectorAll('.pres__indicators .point')];
        let index = 0;
        let busy = false;
        let hasShownLoader = false;

        function render() {
            previous.hidden = index === 0;
            next.hidden = index === sources.length;
            dots.forEach((dot, i) => dot.classList.toggle('current', i === index));
        }

        async function move(direction) {
            const target = index + direction;
            if (busy || target < 0 || target > sources.length) return;
            busy = true;
            previous.disabled = next.disabled = true;
            try {
                if (!hasShownLoader && direction === 1) {
                    hasShownLoader = true;
                    loader.classList.add('is-loading');
                    const pending = sources.map(preload);
                    // Start all four together; do not block on unrelated images.
                    void Promise.allSettled(pending);
                    await delay(reducedMotion.matches ? 0 : 900);
                    loader.classList.remove('is-loading');
                    await pending[target - 1];
                }
                const image = target === 0 ? original : (await preload(sources[target - 1])).cloneNode();
                image.className = 'pres__images_img featured-image';
                if (target !== 0) image.alt = `Demo image ${target}`;
                image.loading = 'eager';
                loader.classList.remove('is-loading');
                await transition(viewport, current, image, direction);
                current = image;
                index = target;
                render();
            } catch (error) {
                console.warn('Property slider:', error);
            } finally {
                loader.classList.remove('is-loading');
                previous.disabled = next.disabled = false;
                busy = false;
            }
        }

        for (const [button, direction] of [[previous, -1], [next, 1]]) {
            button.addEventListener('click', event => {
                event.preventDefault();
                event.stopPropagation();
                void move(direction);
            });
        }
        render();
    }

    document.querySelectorAll('.sp-property-card').forEach(initialize);
})();
