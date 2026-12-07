document.addEventListener("DOMContentLoaded", function () {
    if (typeof Lenis === "undefined") return;

    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
        return;
    }

    const lenis = new Lenis({
        autoRaf: true,
        smoothWheel: true,
        duration: 0.6,
        wheelMultiplier: 1
    });
});