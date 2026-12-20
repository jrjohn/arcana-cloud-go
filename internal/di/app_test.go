package di

import (
	"testing"

	"go.uber.org/fx"
)

func TestAppModule_DependencyGraphValid(t *testing.T) {
	if err := fx.ValidateApp(AppModule); err != nil {
		t.Fatal(err)
	}
}
