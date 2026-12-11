# Universal SDK — Go

Go SDK for **Akamai Bot Manager** (sensor data generation, pixel and SBSD challenges, sec-cpt solving and `_abck` cookie validation) and **DataDome** (interstitial, slider and tags).

## 🔑 Getting API Access

Before using this SDK you need an API key:

1. Go to [sold-out.dev](https://sold-out.dev/), create an account and link your API key.
2. You can even ask for a **free trial** on our [Discord](https://discord.gg/NMRfsunxZ4).

## 📦 Installation

```bash
go get github.com/sold-out-dev/sold-universal-sdk-go
```

## 🔧 Basic Usage

```go
package main

import (
	"context"
	"fmt"

	universalsdk "github.com/sold-out-dev/sold-universal-sdk-go"
)

func main() {
	session := universalsdk.NewSession("your-api-key")

	sensorData, sensorContext, err := session.GenerateSensorData(context.Background(), &universalsdk.SensorInput{
		// Configure sensor parameters
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(sensorData, sensorContext)
}
```

### Session options

```go
session := universalsdk.NewSession("your-api-key").
	WithClient(customHTTPClient).
	WithCompression(universalsdk.CompressionGzip)
```

For drop-in compatibility with the upstream SDK, `WithJwtKey` and `WithOrganization` still
exist but are no-ops: this API authenticates with the API key alone.

### Custom base URL

The API base url defaults to `universalsdk.DefaultBaseUrl` (`https://sold-out.dev`). Override it with `WithBaseUrl`:

```go
session := universalsdk.NewSession("your-api-key").
	WithBaseUrl("https://akamai.example.com") // trailing slashes are stripped
```

Setting it to an empty string falls back to the default.

## 🛡️ Akamai Bot Manager

### Generating Sensor Data

```go
sensorData, sensorContext, err := session.GenerateSensorData(ctx, &universalsdk.SensorInput{
	// Configure sensor parameters
})
```

### Parsing Script Path

```go
scriptPath, err := akamai.ParseScriptPath(reader)
```


### Handling Sec-Cpt Challenges

- `ParseSecCptChallenge`: parse sec-cpt challenges from HTML
- `ParseSecCptChallengeFromJson`: parse from JSON responses
- `GenerateSecCptPayload`: generate challenge response payloads
- `Sleep` / `SleepWithContext`: handle challenge timing requirements

### Cookie Validation

- `IsCookieValid`: check `_abck` cookie validity for a request count
- `IsCookieInvalidated`: determine if more sensors are needed


### Pixel Challenge Solving

```go
pixelData, err := session.GeneratePixelData(ctx, &universalsdk.PixelInput{
	// Pixel challenge parameters
})
```

Pixel parsing helpers: `ParsePixelHtmlVar`, `ParsePixelScriptURL`, `ParsePixelScriptVar`.

### SBSD Challenge Solving

```go
// First request: send the script, keep the returned context.
sbsdData, sbsdContext, err := session.GenerateSbsdData(ctx, &universalsdk.SbsdInput{
	Index:  0,
	Script: script,
	// other SBSD parameters
})

// Subsequent requests: send the context instead of the script.
sbsdData, sbsdContext, err = session.GenerateSbsdData(ctx, &universalsdk.SbsdInput{
	Index:   1,
	Context: sbsdContext,
	// other SBSD parameters
})
```

## 🎯 DataDome

Solve **DataDome** interstitial pages and slider captchas, and generate tags payloads. Every DataDome method returns a
result struct (`Payload` plus `ClientHints`), so fields the API adds later arrive without breaking your code.

### Device check link and challenge bundle

```go
import "github.com/sold-out-dev/sold-universal-sdk-go/datadome"

deviceLink, err := datadome.ParseInterstitialDeviceCheckLink(blockedBody, datadomeCookie, referer)
// or, for a captcha: datadome.ParseSliderDeviceCheckLink(blockedBody, datadomeCookie, referer)
// GET deviceLink with your own client and keep the body as html

// DataDome serves the bundle either inlined or with a <script defer src="...">, per request
var script string
if scriptURL, ok := datadome.ParseChallengeScriptURL(html); ok {
	script = fetch(scriptURL) // same client, proxy and headers as the challenge page
}
```

Pass the bundle as `Script`. The session sends only its sha256 first and the bundle itself only when the API has not
seen it yet, so a bundle crosses the network once for every client, not once per solve.

### Interstitial

```go
result, err := session.GenerateDataDomeInterstitial(ctx, &universalsdk.DataDomeInterstitialInput{
	UserAgent:      userAgent,
	DeviceLink:     deviceLink,
	Html:           html,
	Script:         script,
	AcceptLanguage: acceptLanguage,
	IP:             ip,
})
// POST result.Payload to https://geo.captcha-delivery.com/interstitial/
```

### Slider

```go
result, err := session.GenerateDataDomeSlider(ctx, &universalsdk.DataDomeSliderInput{
	UserAgent:      userAgent,
	DeviceLink:     deviceLink,
	Html:           html,
	Puzzle:         puzzleBase64, // the .jpg image
	Piece:          pieceBase64,  // the .frag.png image
	ParentUrl:      parentUrl,
	Script:         script,
	AcceptLanguage: acceptLanguage,
	IP:             ip,
})
// GET result.Payload (the check URL)
```

### Tags

```go
result, err := session.GenerateDataDomeTags(ctx, &universalsdk.DataDomeTagsInput{
	UserAgent:      userAgent,
	Cid:            datadomeCookie,
	Ddk:            ddk,
	Referer:        referer,
	Type:           "ch", // "ch" the first time, "le" the second
	Version:        version,
	AcceptLanguage: acceptLanguage,
	IP:             ip,
})
// POST result.Payload to DataDome's collector
```

### HTTP/1.1 (`H1`)

`H1` is an optional field specific to this API (code written for the upstream SDK never sets it, and works
unchanged). Set `H1: true` on `DataDomeInterstitialInput` or `DataDomeSliderInput` when your connection to
`geo.captcha-delivery.com` speaks HTTP/1.1: some exits answer in it, and the payload POST then goes over it too. The
payload then declares `http/1.1` instead of `h2`, so it matches the connection that carries it. Leave it false on
HTTP/2, which is what its absence means.

### Client hints

`ClientHints` holds the Accept-CH headers of the device the payload was generated for, keyed by lowercase header
name and ready to send verbatim. Send `sec-ch-ua`, `sec-ch-ua-mobile` and `sec-ch-ua-platform` on every request, and
any other hint only if the site asked for it in its `Accept-CH` response header.

## 📄 License

MIT — see [LICENSE](LICENSE).

---

Fork of the Hyper Solutions SDK, trimmed down to the Akamai part and pointed at our own API.
