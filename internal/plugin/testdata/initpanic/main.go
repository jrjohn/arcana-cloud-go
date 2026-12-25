// Command initpanic is a test plugin that panics while it is brought up.
package main

import (
	"context"

	"github.com/jrjohn/arcana-cloud-go/internal/plugin/api"
)

// ArcanaPlugin is the symbol the server looks up.
var ArcanaPlugin broken

type broken struct{}

func init() { panic("package init failed") }

func (*broken) Info() api.PluginInfo                       { return api.PluginInfo{Key: "initpanic"} }
func (*broken) Init(context.Context, map[string]any) error { return nil }
func (*broken) Start(context.Context) error                { return nil }
func (*broken) Stop(context.Context) error                 { return nil }
func (*broken) Health(context.Context) (api.HealthStatus, error) {
	return api.HealthStatus{}, nil
}

func main() {}
