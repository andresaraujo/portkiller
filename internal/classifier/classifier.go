package classifier

import (
	"strings"

	"portkiller/internal/domain"
)

var (
	webPatterns = []string{
		"nginx", "apache", "httpd", "caddy", "traefik", "haproxy", "envoy",
	}
	dbPatterns = []string{
		"postgres", "mysql", "mariadb", "redis", "mongo", "mongod",
		"sqlite", "cockroach", "cassandra", "elasticsearch",
	}
	devPatterns = []string{
		"node", "npm", "yarn", "pnpm", "deno", "bun",
		"python", "python3", "uvicorn", "gunicorn", "flask",
		"go", "air", "dlv",
		"java", "gradle", "maven",
		"ruby", "rails", "puma",
		"php", "php-fpm",
		"cargo", "rustc",
		"webpack", "vite", "esbuild", "parcel",
		// IDEs and editors
		"webstorm", "intellij", "goland", "pycharm", "rubymine", "phpstorm",
		"rider", "clion", "datagrip", "jetbrains", "idea",
		"zed", "code", "cursor",
		// Languages/runtimes
		"dart", "flutter", "electron",
		"language_server", "lsp", "gopls", "rust-analyzer", "tsserver",
		"embeddings-server",
	}
	sysPatterns = []string{
		"launchd", "systemd", "init", "kernel",
		"sshd", "cupsd", "rapportd", "mDNSResponder",
		// macOS system apps
		"ControlCenter", "Raycast", "OrbStack", "Antigravity",
		"Finder", "Spotlight", "WindowServer",
	}
)

// Classify determines the ProcessType for a given process name
func Classify(name string) domain.ProcessType {
	lower := strings.ToLower(name)

	if matchesAny(lower, webPatterns) {
		return domain.ProcessTypeWeb
	}
	if matchesAny(lower, dbPatterns) {
		return domain.ProcessTypeDatabase
	}
	if matchesAny(lower, devPatterns) {
		return domain.ProcessTypeDev
	}
	if matchesAny(lower, sysPatterns) {
		return domain.ProcessTypeSystem
	}

	return domain.ProcessTypeOther
}

// ClassifyPorts classifies all ports in a slice
func ClassifyPorts(ports []domain.PortInfo) {
	for i := range ports {
		ports[i].ProcessType = Classify(ports[i].ProcessName)
	}
}

// matchesAny checks if name contains any of the patterns as a substring.
// This is sufficient for process name matching - the previous regex word
// boundary check was redundant since strings.Contains already matched first.
func matchesAny(name string, patterns []string) bool {
	for _, pattern := range patterns {
		if strings.Contains(name, pattern) {
			return true
		}
	}
	return false
}
