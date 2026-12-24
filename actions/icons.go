package actions

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/httpclient"

	"app/services"
)

// selfhstIcons is the selfh.st icon collection (https://selfh.st/icons),
// as its repository on GitHub serves it.
const selfhstIcons = "https://raw.githubusercontent.com/selfhst/icons/main"

// MaxLogoBytes is the largest logo a client may have.
const MaxLogoBytes = 512 << 10

var (
	// ErrIconLookupOff reports that looking icons up is turned off.
	ErrIconLookupOff = errors.New("actions: looking up icons is turned off")
	// ErrIconNotFound reports that the collection has no such icon.
	ErrIconNotFound = errors.New("actions: the icon collection has no such icon")
)

// Icon is one icon of the collection.
type Icon struct {
	Name      string `json:"name"`
	Reference string `json:"reference"`
}

// SearchIcons returns the icons whose name contains the query, best matches
// first.
func SearchIcons(ctx context.Context, query string, limit int) ([]Icon, error) {
	icons, err := iconIndex(ctx)
	if err != nil {
		return nil, err
	}

	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return []Icon{}, nil
	}

	var starts, contains []Icon
	for _, icon := range icons {
		name := strings.ToLower(icon.Name)

		switch {
		case strings.HasPrefix(name, query) || strings.HasPrefix(icon.Reference, query):
			starts = append(starts, icon)
		case strings.Contains(name, query) || strings.Contains(icon.Reference, query):
			contains = append(contains, icon)
		}
	}

	matches := append(starts, contains...)

	return matches[:min(limit, len(matches))], nil
}

// FetchIcon downloads an icon of the collection as a PNG image.
func FetchIcon(ctx context.Context, reference string) ([]byte, error) {
	icons, err := iconIndex(ctx)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(icons, func(icon Icon) bool { return icon.Reference == reference }) {
		return nil, ErrIconNotFound
	}

	response, err := httpclient.Timeout(10*time.Second).Get(ctx, selfhstIcons+"/png/"+reference+".png")
	if err != nil {
		return nil, fmt.Errorf("download the %s icon: %w", reference, err)
	}
	if !response.Successful() {
		return nil, ErrIconNotFound
	}

	image := []byte(response.Text())
	if len(image) > MaxLogoBytes || http.DetectContentType(image) != "image/png" {
		return nil, fmt.Errorf("the %s icon isn't a PNG image of at most %d KB", reference, MaxLogoBytes>>10)
	}

	return image, nil
}

// iconIndex returns every icon of the collection, looked up once a day.
func iconIndex(ctx context.Context) ([]Icon, error) {
	if !services.From(ctx).IconLookup {
		return nil, ErrIconLookupOff
	}

	return cache.Remember(ctx, "selfhst:icons", 24*time.Hour, func(ctx context.Context) ([]Icon, error) {
		response, err := httpclient.Timeout(10*time.Second).AcceptJSON().Get(ctx, selfhstIcons+"/index.json")
		if err != nil {
			return nil, fmt.Errorf("look up the icon collection: %w", err)
		}
		if err := response.EnsureSuccessful(); err != nil {
			return nil, fmt.Errorf("look up the icon collection: %w", err)
		}

		listed, err := response.JSON[[]struct {
			Name      string
			Reference string
			PNG       string
		}]()
		if err != nil {
			return nil, fmt.Errorf("read the icon collection: %w", err)
		}

		icons := make([]Icon, 0, len(listed))
		for _, icon := range listed {
			if icon.PNG == "Yes" && icon.Reference != "" {
				icons = append(icons, Icon{Name: icon.Name, Reference: icon.Reference})
			}
		}

		return icons, nil
	})
}
