{{define "property-card"}}

<article class="property-tiles sp-property-card" data-property-id="{{.ID}}">

    <div class="image-section relative">

        <div class="tiles-icons absolute">

            {{if .EcoFriendly}}
            <span class="tiles-btn eco-icon" title="Eco Friendly">
                <svg viewBox="0 0 24 24"
                     width="18"
                     height="18"
                     aria-hidden="true">
                    <path d="M19 3C8 3 3 9 6 16C13 21 21 14 19 3Z"
                          fill="#52B848"/>
                    <path d="M5 21L15 8"
                          stroke="#FFFFFF"
                          stroke-width="1.5"/>
                </svg>
            </span>
            {{end}}

            <button type="button" class="tiles-btn sp-favourite-btn" title="Add to favourites" aria-label="Add to favourites" aria-pressed="false">
                <svg viewBox="0 0 24 24"
                     width="22"
                     height="22"
                     fill="none"
                     stroke="currentColor"
                     stroke-width="2"
                     aria-hidden="true">
                    <path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7
                             l-1.1-1.1a5.5 5.5 0 0 0-7.8 7.8
                             L12 21l8.8-8.6a5.5 5.5 0 0 0 0-7.8z"/>
                </svg>
            </button>

        </div>

        <div class="pres__images">
            <div class="sp-slide-viewport">

            {{if .ImageURL}}
            <img
                class="pres__images_img featured-image"
                src="{{.ImageURL}}"
                alt="{{.Name}}"
                width="640"
                height="417"
                loading="lazy"
                decoding="async"
            >
            {{end}}

            </div>
            <div class="sp-slide-loader" role="status" aria-label="Loading images">
                <span></span><span></span><span></span>
            </div>

            <span class="common-tile indicators pres__indicators"
                  aria-hidden="true">

                <span class="current point"></span>
                <span class="point"></span>
                <span class="point"></span>
                <span class="point"></span>
                <span class="point"></span>

            </span>

            {{if .Price}}
            <span class="listing-price absolute">
                <span class="price-info">
                    {{.Price}}
                </span>
            </span>
            {{end}}

        </div>

        <button type="button" class="sp-slide-arrow sp-slide-prev" aria-label="Previous image" hidden>
            <svg viewBox="0 0 24 24"
                 width="16"
                 height="16"
                 fill="none"
                 stroke="currentColor"
                 stroke-width="2">
                <path d="M15 6L9 12L15 18"/>
            </svg>
        </button>

        <button type="button" class="sp-slide-arrow sp-slide-next" aria-label="Next image">
            <svg viewBox="0 0 24 24"
                 width="16"
                 height="16"
                 fill="none"
                 stroke="currentColor"
                 stroke-width="2">
                <path d="M9 6L15 12L9 18"/>
            </svg>
        </button>

    </div>

    <div class="pres__details">

        <div class="pres__info info-area">

            <div class="{{if .Rating}}reviews pres__reviews pres__rating-review{{else}}sp-unrated-review{{end}}">

                {{if .StarRating}}
                <span class="property-stars"
                      data-rating="{{.StarRating}}">

                    {{if ge .StarRating 1}}★{{end}}
                    {{if ge .StarRating 2}}★{{end}}
                    {{if ge .StarRating 3}}★{{end}}
                    {{if ge .StarRating 4}}★{{end}}
                    {{if ge .StarRating 5}}★{{end}}

                </span>
                {{end}}

                <span class="{{if .Rating}}pres__like has-review{{else}}sp-unrated-icon{{end}}">

                    <svg viewBox="0 0 24 24"
                         width="12"
                         height="12"
                         fill="currentColor"
                         aria-hidden="true">

                        <path d="M2 10h4v12H2zM8 10l5-8
                                 c2 0 3 2 2 5l-1 3h6
                                 c2 0 3 2 2 4l-2 6
                                 c-.4 1-1 2-3 2H8z"/>

                    </svg>

                </span>

                {{if .Rating}}
                <span class="review-general">
                    {{.Rating}}
                </span>

                {{if .ReviewCount}}
                <span class="number-of-review">
                    ({{.ReviewCount}}
                    {{if eq .ReviewCount 1}}Review{{else}}Reviews{{end}})
                </span>
                {{end}}

                {{else}}
                <span class="sp-unrated-label">New</span>
                {{end}}

            </div>

            <span class="property-type">
                {{.Type}}
            </span>

        </div>

        <div class="property-title pres__title ellipsis-1-lines"
             title="{{.Name}}">

            {{.Name}}

        </div>

        {{if .Amenities}}
        <ul class="pres__amenities ellipsis">

            {{range .Amenities}}
            <li>{{.}}</li>
            {{end}}

        </ul>
        {{end}}

        {{if .Location}}
        <div class="property-info property-breadcrumb">

            {{.Location}}

        </div>
        {{end}}

        <div class="cta-btn-all">

            <div class="pres-column">

                {{if eq .Provider "Booking.com"}}
                <img
                    class="sp-provider-logo sp-booking-logo"
                    src="/static/img/partners-logo/booking.svg"
                    alt="Booking.com"
                >

                {{else if eq .Provider "Expedia"}}
                <img
                    class="sp-provider-logo sp-expedia-logo"
                    src="/static/img/partners-logo/expedia.svg"
                    alt="Expedia"
                >

                {{else if eq .Provider "Vrbo"}}
                <img
                    class="sp-provider-logo sp-vrbo-logo"
                    src="/static/img/partners-logo/vrbo.svg"
                    alt="Vrbo"
                >
                {{end}}

            </div>

            <div class="pres__price">

                {{if .URL}}
                <a class="check-dates-btn sp-property-link" href="{{.URL}}" aria-label="Check details for {{.Name}}">CHECK DETAILS</a>
                {{else}}
                <button type="button" class="check-dates-btn" disabled>CHECK DETAILS</button>
                {{end}}

            </div>

        </div>

    </div>

</article>

{{end}}