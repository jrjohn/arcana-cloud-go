// Package main is the arcana-cloud-go server entry point.
//
// The annotations below are the general API info for the generated OpenAPI
// document (api/openapi/openapi.json, served at /api-docs/openapi.json).
// Regenerate with `make openapi` after changing any @Router annotation.
//
//	@title						Arcana Cloud Go API
//	@version					1.0
//	@description				REST API of arcana-cloud-go (controller layer).
//	@securityDefinitions.apikey	BearerAuth
//	@in							header
//	@name						Authorization
//	@description				"Bearer <access_token>"
package main

import (
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"

	"github.com/jrjohn/arcana-cloud-go/internal/di"
)

func main() {
	app := fx.New(
		// Load all application modules via DI
		di.AppModule,

		// Print startup banner
		fx.Invoke(di.PrintBanner),

		// Configure fx logger to use zap
		fx.WithLogger(func(logger *zap.Logger) fxevent.Logger {
			return &fxevent.ZapLogger{Logger: logger}
		}),
	)

	app.Run()
}
