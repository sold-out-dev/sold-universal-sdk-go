package datadome

import (
	"bytes"
	"errors"
	"io"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	jsoniter "github.com/json-iterator/go"
)

var (
	ddRegex          = regexp.MustCompile(`var\s+dd\s*=\s*\{\s*([\s\S]*?)\s*}`)
	singleQuoteRegex = regexp.MustCompile(`'([^']*)'`)
	keyRegex         = regexp.MustCompile(`([^"]|^)(\b\w+)\s*: `)
)

// ParseInterstitialDeviceCheckLink parses the device check url (/interstitial/?initialCid...) from a blocked response body
//
// the datadome cookie is the current value of the 'datadome' cookie
func ParseInterstitialDeviceCheckLink(body io.Reader, datadomeCookie, referer string) (string, error) {
	bodyBytes, err := io.ReadAll(body)
	if err != nil {
		return "", err
	}

	matches := ddRegex.FindSubmatch(bodyBytes)
	if matches == nil || len(matches) < 2 {
		return "", errors.New("DD object not found")
	}

	jsonObject := append([]byte("{"), bytes.TrimSpace(matches[1])...)
	jsonObject = append(jsonObject, []byte("}")...)
	jsonObject = singleQuoteRegex.ReplaceAll(jsonObject, []byte(`"$1"`))
	jsonObject = keyRegex.ReplaceAll(jsonObject, []byte(`$1"$2":`))

	var d dd
	err = jsoniter.Unmarshal(jsonObject, &d)
	if err != nil {
		return "", err
	}

	form := new(orderedForm)
	form.Set("initialCid", d.Cid)
	form.Set("hash", d.Hsh)
	form.Set("cid", datadomeCookie)
	form.Set("referer", referer)
	form.Set("s", strconv.FormatInt(d.S, 10))
	if d.E != "" {
		form.Set("e", d.E)
	}
	form.Set("b", strconv.FormatInt(d.B, 10))
	form.Set("dm", "cd")

	return "https://geo.captcha-delivery.com/interstitial/?" + form.URLEncode(), nil
}

// ParseSliderDeviceCheckLink parses the device check url (/captcha/?initialCid...) from a blocked response body
//
// the datadome cookie is the current value of the 'datadome' cookie
func ParseSliderDeviceCheckLink(body io.Reader, datadomeCookie, referer string) (string, error) {
	bodyBytes, err := io.ReadAll(body)
	if err != nil {
		return "", err
	}

	matches := ddRegex.FindSubmatch(bodyBytes)
	if matches == nil || len(matches) < 2 {
		return "", errors.New("DD object not found")
	}

	jsonObject := append([]byte("{"), bytes.TrimSpace(matches[1])...)
	jsonObject = append(jsonObject, []byte("}")...)

	jsonObject = singleQuoteRegex.ReplaceAll(jsonObject, []byte(`"$1"`))
	jsonObject = keyRegex.ReplaceAll(jsonObject, []byte(`$1"$2":`))

	var d dd
	err = jsoniter.Unmarshal(jsonObject, &d)
	if err != nil {
		return "", err
	}

	if d.T == "bv" {
		return "", errors.New("proxy blocked")
	}

	form := new(orderedForm)
	form.Set("initialCid", d.Cid)
	form.Set("hash", d.Hsh)
	form.Set("cid", datadomeCookie)
	form.Set("t", d.T)
	form.Set("referer", referer)
	form.Set("s", strconv.FormatInt(d.S, 10))
	form.Set("e", d.E)
	form.Set("dm", "cd")

	return "https://geo.captcha-delivery.com/captcha/?" + form.URLEncode(), nil
}

type dd struct {
	Rt  string `json:"rt"`
	Cid string `json:"cid"`
	Hsh string `json:"hsh"`
	B   int64  `json:"b"`
	S   int64  `json:"s"`
	E   string `json:"e"`
	T   string `json:"t"`
}

// orderedForm is a query string whose parameters keep the order they were set
// in, as the challenge pages build the device check link.
type orderedForm struct {
	keys   []string
	values []string
}

func (f *orderedForm) Set(key, value string) {
	f.keys = append(f.keys, key)
	f.values = append(f.values, value)
}

func (f *orderedForm) URLEncode() string {
	var b strings.Builder
	for i, key := range f.keys {
		if i > 0 {
			b.WriteByte('&')
		}
		b.WriteString(url.QueryEscape(key))
		b.WriteByte('=')
		b.WriteString(url.QueryEscape(f.values[i]))
	}
	return b.String()
}
