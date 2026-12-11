package universalsdk

// ClientHints are the Accept-CH client hint headers for the device a payload
// was generated for, keyed by lowercase header name, with values ready to send
// verbatim (already serialized the way Chrome sends them; do not re-quote).
//
// Send sec-ch-ua, sec-ch-ua-mobile and sec-ch-ua-platform on every request,
// and any other hint only if the site asked for it in its Accept-CH response
// header. Nil when the API returned none.
type ClientHints map[string]string

// DataDomeSliderResult is returned by [Session.GenerateDataDomeSlider].
type DataDomeSliderResult struct {
	// Payload is the URL that returns a solved datadome cookie.
	Payload string
	// ClientHints are the Accept-CH headers for the device the payload describes.
	ClientHints ClientHints
}

// DataDomeInterstitialResult is returned by [Session.GenerateDataDomeInterstitial].
type DataDomeInterstitialResult struct {
	// Payload is the form body to POST for a solved datadome cookie.
	Payload string
	// ClientHints are the Accept-CH headers for the device the payload describes.
	ClientHints ClientHints
}

// DataDomeTagsResult is returned by [Session.GenerateDataDomeTags].
type DataDomeTagsResult struct {
	// Payload is the tags body to POST.
	Payload string
	// ClientHints are the Accept-CH headers for the device the payload describes.
	ClientHints ClientHints
}

// clientHints reports no hints as nil, which is what an empty object means.
func clientHints(h ClientHints) ClientHints {
	if len(h) == 0 {
		return nil
	}
	return h
}
