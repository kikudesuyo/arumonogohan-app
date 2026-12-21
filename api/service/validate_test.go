package service

import (
	"strings"
	"testing"

	"github.com/kikudesuyo/arumonogohan-app/api/entity"
)

func TestValidateRecipeInput(t *testing.T) {
	for name, tc := range map[string]struct {
		ingredients string
		ok          bool
	}{
		"normal":   {"卵と米", true},
		"at limit": {strings.Repeat("あ", maxIngredientsLength), true},
		"too long": {strings.Repeat("あ", maxIngredientsLength+1), false},
		"blank":    {"  ", false},
	} {
		err := validateRecipeInput(entity.RecipeInputReq{Ingredients: tc.ingredients})
		if (err == nil) != tc.ok {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestFormatTemperedRecipe(t *testing.T) {
	got := formatRecipeForLine(entity.RecipeInputResp{IsTempered: true})
	if strings.Contains(got, "「」") || got == "" {
		t.Fatalf("formatRecipeForLine() = %q", got)
	}
}
