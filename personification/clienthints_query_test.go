package personification

import (
	"context"
	"testing"

	"github.com/geniusrabbit/udetect"
	"github.com/stretchr/testify/require"
	"github.com/valyala/fasthttp"
)

func queryArgs(raw string) *fasthttp.Args {
	var args fasthttp.Args
	args.Parse(raw)
	return &args
}

func TestClientHintsFromQuerySpellings(t *testing.T) {
	want := &udetect.ClientHints{
		Brands:          []udetect.BrandVersion{{Brand: "Chromium", Version: "124.0.6367.91"}, {Brand: "Google Chrome", Version: "124.0.6367.91"}},
		Platform:        "Windows",
		PlatformVersion: "15.0.0",
		Model:           "",
		Mobile:          boolPtr(false),
	}
	brands := `"Chromium";v="124.0.6367.91", "Google Chrome";v="124.0.6367.91"`
	for name, set := range map[string]map[string]string{
		"push and directclick":  {"ch-ua-full-version-list": brands, "ch-ua-platform": `"Windows"`, "ch-ua-platform-version": `"15.0.0"`, "ch-ua-mobile": "?0"},
		"modirect documented":   {"sec-ch-ua-fullversion-list": brands, "sec-ch-uaplatform": "Windows", "sec-ch-uaplatform-version": "15.0.0", "sec-ch-ua-mobile": "0"},
		"standard header names": {"sec-ch-ua-full-version-list": brands, "sec-ch-ua-platform": `"Windows"`, "sec-ch-ua-platform-version": `"15.0.0"`, "sec-ch-ua-mobile": `"?0"`},
	} {
		t.Run(name, func(t *testing.T) {
			var args fasthttp.Args
			for k, v := range set {
				args.Set(k, v)
			}
			require.Equal(t, want, ClientHintsFromQuery(&args))
		})
	}
}

func TestClientHintsFromQueryPriority(t *testing.T) {
	// The documented key wins over the alternative spelling
	args := queryArgs("ch-ua-platform=Android&sec-ch-ua-platform=Windows&ch-ua-model=Pixel+8&ch-ua-mobile=1")
	ch := ClientHintsFromQuery(args)
	require.Equal(t, "Android", ch.Platform)
	require.Equal(t, "Pixel 8", ch.Model)
	require.Equal(t, boolPtr(true), ch.Mobile)

	// Sec-CH-UA is used when the full version list is absent
	ch = ClientHintsFromQuery(queryArgs(`ch-ua=%22Chromium%22%3Bv%3D%22124%22`))
	require.Equal(t, []udetect.BrandVersion{{Brand: "Chromium", Version: "124"}}, ch.Brands)

	require.Nil(t, ClientHintsFromQuery(queryArgs("ua=x&ip=1.2.3.4")))
	require.Nil(t, ClientHintsFromQuery(nil))
}

func TestParseSFBool(t *testing.T) {
	for in, want := range map[string]*bool{
		"?1": boolPtr(true), "1": boolPtr(true), `"?1"`: boolPtr(true), " ?1 ": boolPtr(true),
		"?0": boolPtr(false), "0": boolPtr(false),
		"": nil, "yes": nil, "?2": nil,
	} {
		require.Equal(t, want, parseSFBool(in), in)
	}
}

func TestIdentifyFromContext(t *testing.T) {
	req := &udetect.Request{UA: "ua", IP: "1.2.3.4"}

	// Without a signature the context detector (dummy) still answers
	person, err := IdentifyFromContext(context.Background(), req, "")
	require.NoError(t, err)
	require.NotNil(t, person)
	require.Equal(t, "ua", person.UserInfo().DeviceInfo().Browser.UA)

	// With a signature its detector and country are used
	ctx := WithSignature(context.Background(), &Signature{Detector: &dummyClient})
	person, err = IdentifyFromContext(ctx, req, "DE")
	require.NoError(t, err)
	require.Equal(t, "DE", person.UserInfo().GeoInfo().Country.ISO2())

	person, err = IdentifyFromContext(ctx, nil, "")
	require.NoError(t, err)
	require.Equal(t, EmptyPerson, person)
}

func boolPtr(v bool) *bool { return &v }

func TestClientHintsFromRequest(t *testing.T) {
	var req fasthttp.Request
	// What a browser sends to a third-party ad server by default
	req.Header.Set("Sec-CH-UA", `"Chromium";v="131", "Microsoft Edge";v="131"`)
	req.Header.Set("Sec-CH-UA-Platform", `"Windows"`)
	req.Header.Set("Sec-CH-UA-Mobile", "?0")
	// What adview adds from getHighEntropyValues
	var args fasthttp.Args
	args.Set("ch-ua-full-version-list", `"Chromium";v="131.0.6778.86", "Microsoft Edge";v="131.0.2903.70"`)
	args.Set("ch-ua-platform-version", `"15.0.0"`)
	args.Set("ch-ua-platform", `"Linux"`)
	req.SetRequestURI("/b/zone?" + args.String())

	ch := ClientHintsFromRequest(&req)
	require.NotNil(t, ch)
	require.Equal(t, "Windows", ch.Platform, "a header wins over the query")
	require.Equal(t, "15.0.0", ch.PlatformVersion, "the query fills what the headers lack")
	require.Equal(t, boolPtr(false), ch.Mobile)
	require.Equal(t, []udetect.BrandVersion{
		{Brand: "Chromium", Version: "131.0.6778.86"},
		{Brand: "Microsoft Edge", Version: "131.0.2903.70"},
	}, ch.Brands, "the full version list from the query beats the major-only Sec-CH-UA header")

	// Headers only, as before
	var plain fasthttp.Request
	plain.Header.Set("Sec-CH-UA-Platform", `"macOS"`)
	plain.SetRequestURI("/b/zone")
	require.Equal(t, "macOS", ClientHintsFromRequest(&plain).Platform)

	var none fasthttp.Request
	none.SetRequestURI("/b/zone?w=100")
	require.Nil(t, ClientHintsFromRequest(&none))
	require.Nil(t, ClientHintsFromRequest(nil))
}

func TestWhoisUsesQueryHints(t *testing.T) {
	var rctx fasthttp.RequestCtx
	rctx.Request.Header.SetUserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	rctx.Request.SetRequestURI("/b/zone?ch-ua-platform=%22Windows%22&ch-ua-platform-version=%2215.0.0%22")
	var got *udetect.Request
	sign := &Signature{Detector: clientFunc(func(req *udetect.Request) { got = req })}
	_, err := sign.Whois(context.Background(), &rctx)
	require.NoError(t, err)
	require.NotNil(t, got.ClientHints)
	require.Equal(t, "15.0.0", got.ClientHints.PlatformVersion)
}

// clientFunc is a detector that records the request.
type clientFunc func(req *udetect.Request)

func (f clientFunc) Detect(_ context.Context, req *udetect.Request) (*udetect.Response, error) {
	f(req)
	return &udetect.Response{}, nil
}
