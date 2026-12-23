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
</head>

<body>

    {{str2html .Header.Header}}

    {{str2html .Page.Body.Content}}

    {{str2html .Footer.Footer}}

    {{if .Header.JSFile}}
    <script defer src="{{.Header.JSFile}}"></script>
    {{end}}

    {{if .Page.Head.JSFile}}
    <script defer src="{{.Page.Head.JSFile}}"></script>
    {{end}}

      <script defer src="https://cdn.jsdelivr.net/npm/lenis@1.3.4/dist/lenis.min.js"></script>
      <script defer src="/static/js/smooth-scroll.js"></script>
    <script defer src="/static/js/favourites.js"></script>
    <script defer src="/static/js/property-slider.js"></script>
    <script defer src="/static/js/property-navigation.js"></script>
<script src="/static/js/location-search.js"></script>
</body>
</html>