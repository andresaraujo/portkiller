package classifier

import (
	"regexp"
	"strings"

	"portkiller/internal/scanner"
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
func Classify(name string) scanner.ProcessType {
	lower := strings.ToLower(name)

	if matchesAny(lower, webPatterns) {
		return scanner.ProcessTypeWeb
	}
	if matchesAny(lower, dbPatterns) {
		return scanner.ProcessTypeDatabase
	}
	if matchesAny(lower, devPatterns) {
		return scanner.ProcessTypeDev
	}
	if matchesAny(lower, sysPatterns) {
		return scanner.ProcessTypeSystem
	}

	return scanner.ProcessTypeOther
}

// ClassifyPorts classifies all ports in a slice
func ClassifyPorts(ports []scanner.PortInfo) {
	for i := range ports {
		ports[i].ProcessType = Classify(ports[i].ProcessName)
	}
}

func matchesAny(name string, patterns []string) bool {
	for _, pattern := range patterns {
		// Check if pattern appears as word or substring
		if strings.Contains(name, pattern) {
			return true
		}
		// Also try regex word boundary match
		re := regexp.MustCompile(`\b` + regexp.QuoteMeta(pattern) + `\b`)
		if re.MatchString(name) {
			return true
		}
	}
	return false
}
