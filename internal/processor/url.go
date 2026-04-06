package processor

import (
	"ai-visibility-processor/internal/config"
	"strings"
)

func extractDomain(rawURL string, cfg config.Config) string {
	d := rawURL
	for _, prefix := range []string{"https://", "http://"} {
		d = strings.TrimPrefix(d, prefix)
	}

	if idx := strings.Index(d, "/"); idx != -1 {
		d = d[:idx]
	}
	if cfg.RemoveWWW {
		d = strings.TrimPrefix(d, "www.")
	}
	if !cfg.CaseSensitiveMatch {
		d = strings.ToLower(d)
	}
	return d
}

func findURLRank(links []string, targets []string, cfg config.Config) (*string, *int) {
	for i, link := range links {
		ld := extractDomain(link, cfg)
		for _, td := range targets {
			if strings.Contains(ld, td) || strings.Contains(td, ld) {
				rank := i + 1
				l := link
				return &l, &rank
			}
		}
	}

	return nil, nil
}
