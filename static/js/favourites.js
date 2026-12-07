(function () {
    'use strict';
    const key = 'sparrow-favourite-properties';
    function read() {
        try {
            const values = JSON.parse(localStorage.getItem(key) || '[]');
            return new Set(Array.isArray(values) ? values.filter(v => typeof v === 'string') : []);
        } catch (_) {
            return new Set();
        }
    }
    let favourites = read();
    function render() {
        document.querySelectorAll('.sp-property-card[data-property-id]').forEach(card => {
            const button = card.querySelector('.sp-favourite-btn');
            if (!button) return;
            const active = favourites.has(card.dataset.propertyId);
            button.classList.toggle('is-favourite', active);
            button.setAttribute('aria-pressed', String(active));
            const label = active ? 'Remove from favourites' : 'Add to favourites';
            button.title = label;
            button.setAttribute('aria-label', label);
        });
    }
    document.addEventListener('click', event => {
        const button = event.target.closest?.('.sp-favourite-btn');
        if (!button) return;
        const id = button.closest('.sp-property-card')?.dataset.propertyId;
        if (!id) return;
        event.preventDefault();
        event.stopPropagation();
        if (favourites.has(id)) favourites.delete(id);
        else favourites.add(id);
        try {
            localStorage.setItem(key, JSON.stringify([...favourites]));
        } catch (error) {
            console.warn('Unable to save favourites', error);
        }
        render();
    }, true);
    window.addEventListener('storage', event => {
        if (event.key === key || event.key === null) {
            favourites = read();
            render();
        }
    });
    render();
})();
