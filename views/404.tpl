<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">

    <title>404 - Page Not Found</title>

    <style>
        * {
            box-sizing: border-box;
        }

        body {
            margin: 0;
            background: #fff;
            color: #222;
            font-family: Arial, sans-serif;
            font-size: 15px;
            line-height: 1.5;
        }

        .error-container {
            max-width: 760px;
            margin: 80px auto 0;
            padding: 20px;
            display: flex;
            align-items: flex-start;
            justify-content: space-between;
            gap: 40px;
        }

        .error-content {
            flex: 1;
            min-width: 0;
        }

        .brand {
            display: inline-block;
            font-size: 38px;
            font-weight: 600;
            color: #18a3a5;
            text-decoration: none;
            margin-bottom: 20px;
        }

        .muted {
            color: #777;
        }

        .request-path {
            overflow-wrap: anywhere;
        }

        .error-image {
            width: 180px;
            flex-shrink: 0;
        }

        @media (max-width: 575px) {
            .error-container {
                margin-top: 40px;
                flex-direction: column;
                gap: 20px;
            }

            .error-image {
                width: 140px;
                align-self: center;
            }

            .brand {
                font-size: 30px;
            }
        }
    </style>
</head>

<body>

    <main class="error-container">

        <div class="error-content">

            <a href="/" class="brand">Sparrow</a>

            <p>
                <strong>404.</strong>
                <span class="muted">That's an error.</span>
            </p>

            <p class="request-path">
                The requested URL {{.RequestPath}}
                was not found on this server.
                <br>
                <span class="muted">That's all we know.</span>
            </p>

        </div>

        <svg class="error-image"
             viewBox="0 0 200 230"
             fill="none"
             stroke="#559bc5"
             stroke-width="2.5"
             stroke-linecap="round"
             stroke-linejoin="round"
             aria-hidden="true">

            <path d="M95 30V12"/>
            <circle cx="95" cy="8" r="5"/>

            <g transform="rotate(-8 95 60)">
                <rect x="58" y="30" width="76" height="60" rx="5"/>
                <circle cx="79" cy="50" r="5"/>
                <circle cx="113" cy="50" r="5"/>
                <path d="M80 76Q96 59 112 76"/>
            </g>

            <path d="M88 92V105M105 92V105"/>

            <rect x="60" y="105" width="76" height="75" rx="5"/>
            <rect x="75" y="120" width="46" height="30" rx="3"/>

            <circle cx="82" cy="165" r="3"/>
            <circle cx="98" cy="165" r="3"/>

            <path d="M60 115L38 125L25 108"/>
            <path d="M18 98L25 108L35 100"/>

            <path d="M136 115L157 130"/>
            <path d="M165 140L180 155"/>
            <path d="M173 163L180 155L189 160"/>

            <path d="M75 180L65 205H48"/>
            <path d="M120 180L133 205H150"/>

            <rect x="18" y="195" width="15" height="9"
                  transform="rotate(-15 18 195)"/>

            <circle cx="166" cy="190" r="8"/>
            <path d="M161 185L171 195M171 185L161 195"/>

            <path d="M92 213L102 207L110 216"/>

        </svg>

    </main>

</body>
</html>