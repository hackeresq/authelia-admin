package actions

import (
	"context"
	"log/slog"
	"regexp"
	"strconv"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/httpclient"

	"app/services"
)

// latestReleaseURL is where GitHub names Authelia's latest release.
const latestReleaseURL = "https://api.github.com/repos/authelia/authelia/releases/latest"

// Version compares the Authelia that runs with the latest one released.
type Version struct {
	// Running is the version of the Authelia in the container, such as
	// 4.39.28, or "" when its command line is out of reach.
	Running string `json:"running"`
	// Latest is the latest release, or "" when it couldn't be looked up.
	Latest string `json:"latest"`
	// UpdateAvailable reports that Latest is newer than Running.
	UpdateAvailable bool `json:"update_available"`
	// ReleaseURL is where the latest release is described.
	ReleaseURL string `json:"release_url"`
}

// CheckVersion looks up both versions. It never fails: a version that can't
// be found out is left empty, because this must not keep the dashboard from
// loading on a machine without Docker access or without the internet.
func CheckVersion(ctx context.Context) Version {
	version := Version{Running: runningVersion(ctx)}

	if services.From(ctx).UpdateCheck {
		version.Latest = latestVersion(ctx)
	}
	if version.Latest != "" {
		version.ReleaseURL = "https://github.com/authelia/authelia/releases/tag/v" + version.Latest
	}

	version.UpdateAvailable = newer(version.Latest, version.Running)

	return version
}

var versionPattern = regexp.MustCompile(`(\d+)\.(\d+)\.(\d+)`)

func runningVersion(ctx context.Context) string {
	commander := services.From(ctx).Commander
	if commander == nil {
		return ""
	}

	return remembered(ctx, "authelia:running-version", 10*time.Minute, time.Minute, func() string {
		output, err := commander.Run(ctx, "--version")
		if err != nil {
			return ""
		}

		return versionPattern.FindString(output)
	})
}

func latestVersion(ctx context.Context) string {
	return remembered(ctx, "authelia:latest-version", 12*time.Hour, time.Hour, func() string {
		release, err := httpclient.Timeout(5*time.Second).AcceptJSON().Get(ctx, latestReleaseURL)
		if err != nil || !release.Successful() {
			slog.InfoContext(ctx, "Authelia's latest release couldn't be looked up.", "error", err)

			return ""
		}

		named, err := release.JSON[struct {
			TagName string `json:"tag_name"`
		}]()
		if err != nil {
			return ""
		}

		return versionPattern.FindString(named.TagName)
	})
}

// remembered caches a lookup, and caches a failed one for a shorter time so
// it's tried again sooner without being tried on every page.
func remembered(ctx context.Context, key string, lifetime, retryAfter time.Duration, lookup func() string) string {
	if cached, ok, err := cache.Get[string](ctx, key); err == nil && ok {
		return cached
	}

	found := lookup()
	if found == "" {
		lifetime = retryAfter
	}
	if err := cache.Put(ctx, key, found, lifetime); err != nil {
		slog.WarnContext(ctx, "A version lookup couldn't be cached.", "error", err)
	}

	return found
}

// newer reports whether version a is newer than version b. An unknown
// version is never newer or older.
func newer(a, b string) bool {
	partsA, partsB := versionPattern.FindStringSubmatch(a), versionPattern.FindStringSubmatch(b)
	if partsA == nil || partsB == nil {
		return false
	}

	for i := 1; i <= 3; i++ {
		numberA, _ := strconv.Atoi(partsA[i])
		numberB, _ := strconv.Atoi(partsB[i])
		if numberA != numberB {
			return numberA > numberB
		}
	}

	return false
}
