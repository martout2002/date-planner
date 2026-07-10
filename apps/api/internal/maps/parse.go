package maps

import (
	"context"
	"encoding/xml"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// ExtractPlaceNames resolves each input (a Google Maps URL or plain place name)
// to one or more human-readable place names.
// A My Maps URL can yield multiple names; all others yield at most one.
func ExtractPlaceNames(ctx context.Context, inputs []string) []string {
	var names []string
	for _, raw := range inputs {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		names = append(names, resolvePlaceNames(ctx, raw)...)
	}
	return names
}

func resolvePlaceNames(ctx context.Context, input string) []string {
	if !strings.HasPrefix(input, "http") {
		return []string{input} // treat as plain name
	}

	// Follow short-link redirects first
	if strings.Contains(input, "maps.app.goo.gl") {
		if resolved := followRedirect(ctx, input); resolved != "" {
			input = resolved
		}
	}

	u, err := url.Parse(input)
	if err != nil {
		return nil
	}

	// Google My Maps: /maps/d/ — fetch KML for all places
	if strings.Contains(u.Path, "/maps/d/") {
		if mid := u.Query().Get("mid"); mid != "" {
			return fetchMyMapsNames(ctx, mid)
		}
	}

	// Regular place URL: /maps/place/NAME/@lat,lng,...
	if name := extractPlaceName(u); name != "" {
		return []string{name}
	}

	return nil
}

func extractPlaceName(u *url.URL) string {
	idx := strings.Index(u.Path, "/place/")
	if idx < 0 {
		return ""
	}
	rest := u.Path[idx+7:]
	if at := strings.Index(rest, "/@"); at >= 0 {
		rest = rest[:at]
	}
	if slash := strings.Index(rest, "/"); slash >= 0 {
		rest = rest[:slash]
	}
	name, err := url.PathUnescape(strings.ReplaceAll(rest, "+", " "))
	if err != nil {
		return strings.ReplaceAll(rest, "+", " ")
	}
	return strings.TrimSpace(name)
}

func followRedirect(ctx context.Context, shortURL string) string {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, shortURL, nil)
	if err != nil {
		return ""
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	return resp.Request.URL.String()
}

func fetchMyMapsNames(ctx context.Context, mid string) []string {
	kmlURL := "https://www.google.com/maps/d/kml?forcekml=1&mid=" + mid
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, kmlURL, nil)
	if err != nil {
		return nil
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20)) // 1 MB cap
	if err != nil {
		return nil
	}

	type Placemark struct {
		Name string `xml:"name"`
	}
	var kml struct {
		Placemarks []Placemark `xml:"Document>Placemark"`
	}
	if err := xml.Unmarshal(body, &kml); err != nil {
		return nil
	}

	names := make([]string, 0, len(kml.Placemarks))
	for _, p := range kml.Placemarks {
		if p.Name != "" {
			names = append(names, p.Name)
		}
	}
	return names
}
