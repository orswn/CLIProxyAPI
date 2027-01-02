package api

import (
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/api/handlers/management"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
)

func TestManagementBedrockMantleRoutesAreV8Only(t *testing.T) {
	cfg := &config.Config{AuthDir: t.TempDir()}
	s := &Server{cfg: cfg, engine: gin.New(), mgmt: management.NewHandler(cfg, "", nil)}
	s.managementRoutesEnabled.Store(true)
	s.registerManagementRoutes()

	routes := make(map[string]bool)
	for _, route := range s.engine.Routes() {
		routes[route.Method+" "+route.Path] = true
	}
	for _, route := range []string{
		"GET /bedrock-mantle-auth-url",
		"GET /bedrock-mantle-choices",
		"POST /bedrock-mantle-select",
		"POST /bedrock-mantle-key",
	} {
		method, path, _ := strings.Cut(route, " ")
		if !routes[method+" /v8/management"+path] {
			t.Errorf("missing route %s /v8/management%s", method, path)
		}
		if routes[method+" /v0/management"+path] {
			t.Errorf("retired route still registered: %s /v0/management%s", method, path)
		}
	}
}
