package app

import (
	"context"
	"testing"

	"go.uber.org/zap"

	"github.com/y3owk1n/neru/internal/adapter/logger"
	"github.com/y3owk1n/neru/internal/app/services"
	"github.com/y3owk1n/neru/internal/config"
	"github.com/y3owk1n/neru/internal/domain/hint"
	"github.com/y3owk1n/neru/internal/ports/mocks"
)

// TestRegisterOtherLabelDirectionGenerators_PreSeedsEveryDirection verifies
// that the app initializer registers a generator for every label direction,
// whichever one is configured, so the per-activation override path
// (`hints --label-direction <other>`) resolves to a real generator instead
// of silently falling back to the default.
func TestRegisterOtherLabelDirectionGenerators_PreSeedsEveryDirection(t *testing.T) {
	for _, configuredRaw := range []string{"", "normal", "reverse", "spatial"} {
		t.Run("configured "+configuredRaw, func(t *testing.T) {
			cfg := config.DefaultConfig()
			cfg.Hints.LabelDirection = configuredRaw

			primaryGen, primaryGenErr := hint.NewAlphabetGenerator(
				cfg.Hints.HintCharacters,
				hint.LabelDirectionFromString(cfg.Hints.LabelDirectionForApp("")),
			)
			if primaryGenErr != nil {
				t.Fatalf("NewAlphabetGenerator(primary) error: %v", primaryGenErr)
			}

			hintService := services.NewHintService(
				&mocks.MockAccessibilityPort{},
				&mocks.MockOverlayPort{},
				&mocks.MockSystemPort{},
				primaryGen,
				cfg.Hints,
				logger.Get(),
				nil,
			)

			app := &App{
				ctx:    context.Background(),
				logger: zap.NewNop(),
			}

			registerOtherLabelDirectionGenerators(app, hintService, cfg)

			seen := make(map[hint.Generator]hint.LabelDirection)

			for _, direction := range hint.LabelDirections() {
				got := hintService.Generator(direction.String())
				if got == nil {
					t.Fatalf("Generator(%s) returned nil", direction)
				}

				if got.LabelDirection() != direction {
					t.Errorf("Generator(%s).LabelDirection() = %v, want %v",
						direction, got.LabelDirection(), direction)
				}

				if other, ok := seen[got]; ok {
					t.Errorf("Generator(%s) is the same instance as Generator(%s)", direction, other)
				}

				seen[got] = direction
			}
		})
	}
}
