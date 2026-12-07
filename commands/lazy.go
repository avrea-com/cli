package commands

import (
	"regexp"
	"slices"
	"strings"
	"sync"
)

// Compile command-specific patterns only when used, once per process. Help and
// completion must not pay to initialize unrelated commands. OnceValue also
// preserves MustCompile's panic if a developer introduces an invalid pattern.
func lazyRegexp(pattern string) func() *regexp.Regexp {
	return sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(pattern) })
}

// miscasedID reports whether value is an ID one of the patterns matches once
// lowercased, but not as written. IDs are lowercase and names and slugs match
// in any case, so such a value would otherwise be matched as a name or slug.
func miscasedID(value string, patterns ...func() *regexp.Regexp) bool {
	lower := strings.ToLower(value)
	return lower != value && slices.ContainsFunc(patterns, func(pattern func() *regexp.Regexp) bool {
		return pattern().MatchString(lower)
	})
}
