(()=>{'use strict';
function go(box){const input=box?.querySelector('.autocomplete-input');const q=new URLSearchParams({search:input?.value.trim()||'San Francisco'});const guests=box?.querySelector('.auto-guest-input')?.value.match(/\d+/);if(guests)q.set('guests',guests[0]);location.assign('/refine?'+q.toString());}
window.addEventListener('click',e=>{const b=e.target.closest('[property-search-btn="search-btn"],.search-submit-btn');if(!b)return;e.preventDefault();e.stopImmediatePropagation();go(b.closest('.property-search')||b.closest('section'));},true);
window.addEventListener('keydown',e=>{if(e.key==='Enter'&&e.target.matches('.autocomplete-input')){e.preventDefault();e.stopImmediatePropagation();go(e.target.closest('.property-search')||e.target.closest('section'));}},true);
window.addEventListener('input',e=>{if(e.target.matches('.property-search .autocomplete-input'))e.stopImmediatePropagation();},true);
})();
