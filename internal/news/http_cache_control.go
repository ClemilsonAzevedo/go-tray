package news

import (
	"strconv"
	"strings"
	"time"
)

type cacheDirectives struct {
	present                 bool
	hasMaxAge               bool
	maxAge                  time.Duration
	hasStaleWhileRevalidate bool
	staleWhileRevalidate    time.Duration
	noCache                 bool
	noStore                 bool
}

func parseCacheDirectives(values []string) cacheDirectives {
	directives := cacheDirectives{present: len(values) > 0}
	for _, value := range values {
		for _, part := range splitCacheControl(value) {
			name, argument, hasArgument := strings.Cut(strings.TrimSpace(part), "=")
			name = strings.ToLower(strings.TrimSpace(name))
			argument = strings.Trim(strings.TrimSpace(argument), `"`)

			switch name {
			case "max-age":
				if hasArgument {
					if age, ok := cacheDirectiveDuration(argument); ok {
						directives.hasMaxAge = true
						directives.maxAge = age
					}
				}
			case "stale-while-revalidate":
				if hasArgument {
					if age, ok := cacheDirectiveDuration(argument); ok {
						directives.hasStaleWhileRevalidate = true
						directives.staleWhileRevalidate = age
					}
				}
			case "no-cache":
				directives.noCache = true
			case "no-store":
				directives.noStore = true
			}
		}
	}
	return directives
}

func splitCacheControl(value string) []string {
	var parts []string
	start := 0
	quoted := false
	escaped := false
	for index, char := range value {
		if escaped {
			escaped = false
			continue
		}
		if quoted && char == '\\' {
			escaped = true
			continue
		}
		if char == '"' {
			quoted = !quoted
			continue
		}
		if char == ',' && !quoted {
			parts = append(parts, value[start:index])
			start = index + 1
		}
	}
	return append(parts, value[start:])
}

func cacheDirectiveDuration(value string) (time.Duration, bool) {
	seconds, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return 0, false
	}
	const maximumSeconds = uint64(1<<63-1) / uint64(time.Second)
	if seconds > maximumSeconds {
		return time.Duration(1<<63 - 1), true
	}
	return time.Duration(seconds) * time.Second, true
}
