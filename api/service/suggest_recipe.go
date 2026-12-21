package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/kikudesuyo/arumonogohan-app/api/entity"
	"github.com/kikudesuyo/arumonogohan-app/api/repository"
)

// maxIngredientsLength は食材の入力の上限（文字数）。AI の利用料を抑える。
const maxIngredientsLength = 500

// ErrInvalidIngredients は食材が空か長すぎることを表す。
var ErrInvalidIngredients = errors.New("ingredients must be 1 to 500 characters")

func validateRecipeInput(req entity.RecipeInputReq) error {
	n := utf8.RuneCountInString(strings.TrimSpace(req.Ingredients))
	if n == 0 || n > maxIngredientsLength || utf8.RuneCountInString(req.MenuCategory) > 50 {
		return ErrInvalidIngredients
	}
	return nil
}

func SuggestRecipe(ctx context.Context, req entity.RecipeInputReq) (entity.RecipeInputResp, error) {
	if err := validateRecipeInput(req); err != nil {
		return entity.RecipeInputResp{}, err
	}
	// Server の WriteTimeout より先に打ち切る。
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()

	geminiAI, err := repository.NewGeminiAI(ctx)
	if err != nil {
		return entity.RecipeInputResp{}, fmt.Errorf("failed to create GeminiAI client: %w", err)
	}
	isTempered, err := isPromptTempered(geminiAI, ctx, req)
	if err != nil {
		return entity.RecipeInputResp{}, fmt.Errorf("prompt tampering check failed: %w", err)
	}
	if isTempered {
		return entity.RecipeInputResp{
			IsTempered: true,
		}, nil
	}

	tools := []repository.Tool{
		repository.MakeToolFromStruct[entity.RecipeInputResp]("submit_recipe", "ユーザーに提案するレシピを送信する"),
	}

	prompt := fmt.Sprintf(
		`ユーザーが提供した食材を使って、創造的で美味しいレシピを一つ提案してください。
		食材が不十分でレシピが作れない場合は、その旨をsummaryフィールドで伝えてください。
		料理カテゴリ: %s
		食材: %s`,
		req.MenuCategory,
		req.Ingredients,
	)

	aiRecipe, err := repository.GetGeminiJSONResp[entity.RecipeInputResp](geminiAI, ctx, prompt, tools)
	if err != nil {
		return entity.RecipeInputResp{}, fmt.Errorf("AI generate failed: %w", err)
	}
	return aiRecipe, nil
}
