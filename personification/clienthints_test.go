package personification

import (
	"testing"

	"github.com/geniusrabbit/udetect"
	"github.com/stretchr/testify/require"
	"github.com/valyala/fasthttp"
)

func TestParseBrandList(t *testing.T) {
	got := ParseBrandList(`"Chromium";v="124", "Google Chrome";v="124", "Not-A.Brand";v="99"`)
	require.Equal(t, []udetect.BrandVersion{{Brand: "Chromium", Version: "124"}, {Brand: "Google Chrome", Version: "124"}, {Brand: "Not-A.Brand", Version: "99"}}, got)

	// GREASE brands contain separators inside quotes
	got = ParseBrandList(`"Not;A=Brand";v="8", "Chromium";v="129.0.6668.59"`)
	require.Equal(t, []udetect.BrandVersion{{Brand: "Not;A=Brand", Version: "8"}, {Brand: "Chromium", Version: "129.0.6668.59"}}, got)

	require.Empty(t, ParseBrandList(""))
}

func TestClientHintsFromHeaders(t *testing.T) {
	var h fasthttp.RequestHeader
	require.Nil(t, ClientHintsFromHeaders(&h))

	h.Set("Sec-CH-UA", `"Chromium";v="124", "Google Chrome";v="124"`)
	h.Set("Sec-CH-UA-Full-Version-List", `"Chromium";v="124.0.6367.91", "Google Chrome";v="124.0.6367.91"`)
	h.Set("Sec-CH-UA-Mobile", "?0")
	h.Set("Sec-CH-UA-Platform", `"Windows"`)
	h.Set("Sec-CH-UA-Platform-Version", `"15.0.0"`)
	h.Set("Sec-CH-UA-Model", `""`)
	ch := ClientHintsFromHeaders(&h)
	require.NotNil(t, ch)
	require.Equal(t, "Windows", ch.Platform)
	require.Equal(t, "15.0.0", ch.PlatformVersion)
	require.Equal(t, "124.0.6367.91", ch.Brands[1].Version, "full version list wins")
	require.NotNil(t, ch.Mobile)
	require.False(t, *ch.Mobile)
	require.Empty(t, ch.Model)
}

func TestWhoisSetsAcceptCH(t *testing.T) {
	var ctx fasthttp.RequestCtx
	ctx.Request.Header.Set("Sec-CH-UA-Platform", `"Android"`)
	sign := &Signature{UUIDName: "uid", SessidName: "sid"}
	_, _ = sign.Whois(t.Context(), &ctx)
	require.Equal(t, AcceptCHValue, string(ctx.Response.Header.Peek("Accept-CH")))
}
