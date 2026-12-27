package di

import (
	"go.uber.org/fx"

	"github.com/jrjohn/arcana-cloud-go/api/openapi"

	httpctrl "github.com/jrjohn/arcana-cloud-go/internal/controller/http"
	"github.com/jrjohn/arcana-cloud-go/internal/domain/service"
	"github.com/jrjohn/arcana-cloud-go/internal/middleware"
	"github.com/jrjohn/arcana-cloud-go/internal/security"
)

// ControllerModule provides HTTP controller dependencies
var ControllerModule = fx.Module("controller",
	fx.Provide(
		provideAuthController,
		provideUserController,
		providePluginController,
		provideSSRController,
		provideOpenAPIController,
	),
)

func provideAuthController(
	authService service.AuthService,
	securityService *security.SecurityService,
	authMiddleware *middleware.AuthMiddleware,
) *httpctrl.AuthController {
	return httpctrl.NewAuthController(authService, securityService, authMiddleware)
}

func provideUserController(
	userService service.UserService,
	securityService *security.SecurityService,
	authMiddleware *middleware.AuthMiddleware,
	accessPolicy service.UserAccessPolicy,
) *httpctrl.UserController {
	return httpctrl.NewUserController(userService, securityService, authMiddleware, accessPolicy)
}

func providePluginController(
	pluginService service.PluginService,
	authMiddleware *middleware.AuthMiddleware,
) *httpctrl.PluginController {
	return httpctrl.NewPluginController(pluginService, authMiddleware)
}

func provideSSRController(
	ssrService service.SSRService,
	authMiddleware *middleware.AuthMiddleware,
) *httpctrl.SSRController {
	return httpctrl.NewSSRController(ssrService, authMiddleware)
}

func provideOpenAPIController() *httpctrl.OpenAPIController {
	return httpctrl.NewOpenAPIController(openapi.Spec)
}
