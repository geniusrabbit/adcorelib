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
