{{define "property-tiles"}}

<div class="tiles-wrapper">

    {{if .Properties}}

    <div class="pres__row-container">

        {{range .Properties}}
            {{template "property-card" .}}
        {{end}}

    </div>

    {{else}}

    <div class="property-empty-state">
        No properties found
    </div>

    {{end}}

</div>

{{end}}