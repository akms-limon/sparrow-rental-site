<!DOCTYPE html>
<html lang="{{.Header.Language}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport"
          content="width=device-width, initial-scale=1.0">

    <title>{{if .Page.Head.Title}}{{.Page.Head.Title}}{{else}}{{.Header.SiteName}}{{end}}</title>

    {{if .Page.Head.CanonicalURL}}
    <link rel="canonical" href="{{.Page.Head.CanonicalURL}}">
    {{end}}

    {{if .Header.Favicon}}
    <link rel="icon" href="{{.Header.Favicon}}">
    {{end}}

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
    <script src="{{.Header.JSFile}}"></script>
    {{end}}

    {{if .Page.Head.JSFile}}
    <script src="{{.Page.Head.JSFile}}"></script>
    {{end}}

</body>
</html>