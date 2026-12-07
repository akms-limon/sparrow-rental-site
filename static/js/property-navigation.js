(() => {
    'use strict';
    document.querySelectorAll('.sp-property-card').forEach(card => {
        const link = card.querySelector('.sp-property-link');
        if (!link) return;
        card.addEventListener('click', event => {
            if (event.defaultPrevented || event.button !== 0 ||
                event.target.closest('a, button, .eco-icon, input, select, textarea') ||
                window.getSelection()?.toString()) return;
            if (event.ctrlKey || event.metaKey) window.open(link.href, '_blank', 'noopener');
            else window.location.assign(link.href);
        });
    });
})();
