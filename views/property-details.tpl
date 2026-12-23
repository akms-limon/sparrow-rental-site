<!DOCTYPE html>
<html lang="{{.Header.Language}}">
<head>
    <meta charset="UTF-8">

      <style>
            html.page-loading body {
                  visibility: hidden;
            }
      </style>

      <script>
            document.documentElement.classList.add("page-loading");

            document.addEventListener("DOMContentLoaded", function () {
                  requestAnimationFrame(function () {
                        document.documentElement.classList.remove("page-loading");
                  });
            });

            // Fallback to prevent a permanently blank page.
            setTimeout(function () {
                  document.documentElement.classList.remove("page-loading");
            }, 3000);
      </script>

    <meta name="viewport"
          content="width=device-width, initial-scale=1.0">

      <link rel="preconnect" href="https://cdn.123presto.com">
      <link rel="preconnect" href="https://cdn.jsdelivr.net">

    <title>{{if .Page.Head.Title}}{{.Page.Head.Title}}{{else}}{{.Header.SiteName}}{{end}}</title>

    {{if .Page.Head.CanonicalURL}}
    <link rel="canonical" href="{{.Page.Head.CanonicalURL}}">
    {{end}}

    <link rel="icon" type="image/x-icon" href="/static/img/favicon.ico">

    {{if .Page.Head.MetaInfo.MetaDescription}}
    <meta name="description"
          content="{{.Page.Head.MetaInfo.MetaDescription}}">
    {{end}}

    {{if .Page.Head.MetaInfo.MetaKeywords}}
    <meta name="keywords"
          content="{{.Page.Head.MetaInfo.MetaKeywords}}">
    {{end}}

    {{if .Page.Head.MetaInfo.OGTitle}}
    <meta property="og:title"
          content="{{.Page.Head.MetaInfo.OGTitle}}">
    {{end}}

    {{if .Page.Head.MetaInfo.OGDescription}}
    <meta property="og:description"
          content="{{.Page.Head.MetaInfo.OGDescription}}">
    {{end}}

    {{if .Page.Head.MetaInfo.OGImage}}
    <meta property="og:image"
          content="{{.Page.Head.MetaInfo.OGImage}}">
    {{end}}

    {{if .Page.Head.MetaInfo.OGURL}}
    <meta property="og:url"
          content="{{.Page.Head.MetaInfo.OGURL}}">
    {{end}}

    {{if .Header.CSSFile}}
    <link rel="stylesheet" href="{{.Header.CSSFile}}">
    {{end}}

    {{if .Header.TemplateCSSFile}}
    <link rel="stylesheet" href="{{.Header.TemplateCSSFile}}">
    {{end}}

    {{if .Page.Head.CSSFile}}
    <link rel="stylesheet" href="{{.Page.Head.CSSFile}}">
    {{end}}

    <!-- Local property tiles stylesheet -->
    <link rel="stylesheet" href="/static/css/property-tiles.css">
<link rel="stylesheet" href="/static/css/browse.css">
<link rel="stylesheet" href="/static/css/property-details.css">
</head>

<body>

    {{str2html .Header.Header}}

    <main class="pd-layout">
      <div class="pd-content">
        <div class="pd-gallery">
          {{range $i, $image := .Gallery}}<button type="button" class="pd-photo" data-photo="{{$image}}"><img src="{{$image}}" alt="Illustrative property photo"></button>{{end}}
          <button type="button" class="pd-more-photos">View More Photos</button>
        </div>
        <small class="pd-demo">Illustrative property images</small>
        <h1>{{if .Item.Property.Counts.Bedrooms}}{{.Item.Property.Counts.Bedrooms}} Bedroom {{end}}{{.Card.Type}}{{if .Card.Location}} in {{.Card.Location}}{{end}}</h1>
        <h2 class="pd-name">{{.Card.Name}}</h2>
        <div class="pd-description" id="pd-description">{{if .Item.Property.Description}}<p>{{.Item.Property.Description}}</p>{{else}}<p>Detailed description is not available.</p>{{end}}<p>{{if .Item.Property.Counts.Bedrooms}}{{.Item.Property.Counts.Bedrooms}} bedrooms · {{end}}{{if .Item.Property.Counts.Bathrooms}}{{.Item.Property.Counts.Bathrooms}} bathrooms · {{end}}{{if .Item.Property.Counts.Guests}}{{.Item.Property.Counts.Guests}} guests{{end}}</p></div>
        <button class="pd-show" type="button" aria-expanded="false" aria-controls="pd-description" hidden>Show more ⌄</button>
        <section class="pd-amenity-section"><h2>Amenities</h2><ul class="pd-amenities">{{range .Item.Property.TopAmenities}}<li>✓ {{.}}</li>{{else}}<li>Amenities not provided.</li>{{end}}</ul></section>
        <section class="pd-panel"><h2>Facility Overview</h2><div class="pd-facilities"><div><h3>General</h3><ul>{{if .Item.Property.Counts.Bedrooms}}<li>{{.Item.Property.Counts.Bedrooms}} bedrooms</li>{{end}}{{if .Item.Property.Counts.Bathrooms}}<li>{{.Item.Property.Counts.Bathrooms}} bathrooms</li>{{end}}{{if .Item.Property.Counts.Guests}}<li>Up to {{.Item.Property.Counts.Guests}} guests</li>{{end}}</ul></div><div><h3>Amenities</h3><ul>{{range .Item.Property.TopAmenities}}<li>{{.}}</li>{{else}}<li>Not provided</li>{{end}}</ul></div></div></section>
        <section class="pd-panel"><h2>Policies</h2><h3>Pet Policy</h3><p>Confirm pet and other property policies with the booking partner.</p></section>
      </div>
      <aside class="pd-sidebar">
        <section class="pd-side-card pd-trip"><h2 id="pd-trip-title">Your trip</h2><div class="pd-trip-body"><p>Save this stay to your trip on this device.</p><div class="pd-trip-grid"><div><img src="{{.Card.ImageURL}}" alt="Illustrative property photo"><strong>{{.Card.Name}}</strong><small>{{.Card.Location}}</small></div><div class="pd-empty">＋<br>Another stay</div><div class="pd-empty">＋<br>Another stay</div></div><button type="button" id="pd-save" data-id="{{.Card.ID}}" class="pd-button">Save stay</button></div></section>
        <section class="pd-side-card pd-booking"><h2>Check {{.Card.Type}} Availability</h2><p>Nightly rates from:</p><strong>{{if .Card.Price}}{{.Card.Price}}{{else}}Contact partner{{end}}</strong>{{if .PartnerURL}}<a class="pd-button" href="{{.PartnerURL}}" rel="noopener noreferrer">Check Availability</a>{{else}}<p>Booking link unavailable.</p>{{end}}<small>You will be redirected to {{.Card.Provider}}</small></section>
      </aside>
    </main>
    <dialog class="pd-dialog"><button type="button" class="pd-close" aria-label="Close photos">×</button><button type="button" class="pd-prev" aria-label="Previous photo">‹</button><img alt="Illustrative property photo"><button type="button" class="pd-next" aria-label="Next photo">›</button></dialog>
    <script defer src="/static/js/property-details.js"></script>

    {{str2html .Footer.Footer}}

    {{if .Header.JSFile}}
    <script defer src="{{.Header.JSFile}}"></script>
    {{end}}

    

      <script defer src="https://cdn.jsdelivr.net/npm/lenis@1.3.4/dist/lenis.min.js"></script>
      <script defer src="/static/js/smooth-scroll.js"></script>
    <script defer src="/static/js/favourites.js"></script>
    <script defer src="/static/js/property-slider.js"></script>
    <script defer src="/static/js/property-navigation.js"></script>
<script src="/static/js/location-search.js"></script>
</body>
</html>