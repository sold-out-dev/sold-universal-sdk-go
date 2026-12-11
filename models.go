package universalsdk

type SensorInput struct {
	// Abck is the _abck cookie retrieved from your cookiejar.
	// Make sure you always retrieve it fresh from the cookiejar as it gets updated while making requests.
	Abck string `json:"abck"`

	// Bmsz is the bm_sz cookie retrieved from your cookiejar, make sure you always retrieve it fresh from the cookiejar.
	Bmsz string `json:"bmsz"`

	// Version is the akamai version, this will usually be "2"
	Version string `json:"version"`

	// PageUrl is the page url that loaded the akamai script, it is the same URL as the referer header on the sensor posts
	PageUrl string `json:"pageUrl"`

	// UserAgent must be a Chrome Windows User-Agent.
	UserAgent string `json:"userAgent"`

	// Script is mutually exclusive with [SensorInput.Context], the first sensor request should include the script field.
	// 	Subsequent request should only include the Context.
	Script string `json:"script"`

	// ScriptUrl is the full URL where you are posting sensor data to
	ScriptUrl string `json:"scriptUrl"`

	AcceptLanguage string `json:"acceptLanguage"`
	IP             string `json:"ip"`
	Context        string `json:"context"`
}

type PixelInput struct {
	// UserAgent must be a Chrome Windows User-Agent.
	UserAgent      string `json:"userAgent"`
	HTMLVar        string `json:"htmlVar"`
	ScriptVar      string `json:"scriptVar"`
	AcceptLanguage string `json:"acceptLanguage"`
	IP             string `json:"ip"`
}

type SbsdInput struct {
	Index int `json:"index"`
	// UserAgent must be a Chrome Windows User-Agent.
	UserAgent string `json:"userAgent"`
	Uuid      string `json:"uuid"`
	PageUrl   string `json:"pageUrl"`
	OCookie   string `json:"o"`

	// Script is mutually exclusive with [SbsdInput.Context], the first sbsd request should include the script field.
	// 	Subsequent requests should only include the Context.
	Script string `json:"script"`

	AcceptLanguage string `json:"acceptLanguage"`
	IP             string `json:"ip"`
	Context        string `json:"context"`
}

type DynamicInput struct {
	// Script is the akamai script's contents.
	Script string `json:"script"`
}

type DataDomeSliderInput struct {
	// UserAgent must be a Chrome Windows User-Agent.
	UserAgent string `json:"userAgent"`

	// DeviceLink is the URL that contains the script and starts like this:
	// https://geo.captcha-delivery.com/captcha/?initialCid
	DeviceLink string `json:"deviceLink"`

	// Html is the response body of the GET request to the DeviceLink
	Html string `json:"html"`

	// Puzzle is the captcha puzzle image bytes, base64 encoded.
	// The URL that returns the puzzle looks like this:
	// https://dd.prod.captcha-delivery.com/image/2024-xx-xx/hash.jpg
	Puzzle string `json:"puzzle"`

	// Piece is the captcha puzzle piece image bytes, base64 encoded.
	// The URL that returns the puzzle looks like this:
	// https://dd.prod.captcha-delivery.com/image/2024-xx-xx/hash.frag.png
	Piece string `json:"piece"`

	ParentUrl string `json:"parentUrl"`

	// Script is the DataDome challenge bundle the page loads with a
	// <script defer src="..."> tag. Use datadome.ParseChallengeScriptURL on the
	// Html to find its URL, then GET that URL with the same client and pass the
	// response body here. Leave it empty when the page inlines the bundle.
	//
	// The session sends only the bundle's sha256, and sends the bundle itself
	// when the API answers that it has not seen it yet.
	Script string `json:"script,omitempty"`

	AcceptLanguage string `json:"acceptLanguage"`
	IP             string `json:"ip"`

	// H1 is specific to this API, not part of the upstream SDK: set it when your
	// connection to geo.captcha-delivery.com speaks HTTP/1.1 (some exits answer
	// in it, and the payload POST then goes over it too). The payload then
	// declares http/1.1 instead of h2, so it matches the connection that
	// carries it. Leave it false on HTTP/2, which is what its absence means.
	H1 bool `json:"h1,omitempty"`
}

type DataDomeInterstitialInput struct {
	// UserAgent must be a Chrome Windows User-Agent.
	UserAgent string `json:"userAgent"`

	// DeviceLink is the URL that contains the script and starts like this:
	// https://geo.captcha-delivery.com/interstitial/?initialCid
	DeviceLink string `json:"deviceLink"`

	// Html is the response body of the GET request to the DeviceLink
	Html string `json:"html"`

	// Script is the DataDome challenge bundle the page loads with a
	// <script defer src="..."> tag. Use datadome.ParseChallengeScriptURL on the
	// Html to find its URL, then GET that URL with the same client and pass the
	// response body here. Leave it empty when the page inlines the bundle.
	//
	// The session sends only the bundle's sha256, and sends the bundle itself
	// when the API answers that it has not seen it yet.
	Script string `json:"script,omitempty"`

	AcceptLanguage string `json:"acceptLanguage"`
	IP             string `json:"ip"`

	// H1 is specific to this API, not part of the upstream SDK: set it when your
	// connection to geo.captcha-delivery.com speaks HTTP/1.1 (some exits answer
	// in it, and the payload POST then goes over it too). The payload then
	// declares http/1.1 instead of h2, so it matches the connection that
	// carries it. Leave it false on HTTP/2, which is what its absence means.
	H1 bool `json:"h1,omitempty"`
}

type DataDomeTagsInput struct {
	// UserAgent must be a Chrome Windows User-Agent.
	UserAgent string `json:"userAgent"`

	// Cid is the current datadome cookie.
	Cid string `json:"cid"`
	// Ddk is the site key, static for each site: parse it from the /js/ request.
	Ddk string `json:"ddk"`
	// Referer is the referer header of the payload POST.
	Referer string `json:"referer"`
	// Type is "ch" the first time, "le" the second.
	Type string `json:"type"`

	// Version is the value of the ddv form field.
	Version        string `json:"version"`
	AcceptLanguage string `json:"acceptLanguage"`
	IP             string `json:"ip"`
}

type apiResponse struct {
	Payload  string      `json:"payload"`
	Swhanedl string      `json:"swhanedl,omitempty"`
	Context  string      `json:"context,omitempty"`
	TimeZone string      `json:"timeZone,omitempty"`
	ClientId string      `json:"clientId,omitempty"`
	Headers  ClientHints `json:"headers"`
	Error    string      `json:"error"`
}

type Headers struct {
	DeviceMemory    string `json:"sec-ch-device-memory"`
	Mobile          string `json:"sec-ch-ua-mobile"`
	Arch            string `json:"sec-ch-ua-arch"`
	Platform        string `json:"sec-ch-ua-platform"`
	Model           string `json:"sec-ch-ua-model"`
	FullVersionList string `json:"sec-ch-ua-full-version-list"`
}
