package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/kikudesuyo/arumonogohan-app/api/entity"
	"github.com/kikudesuyo/arumonogohan-app/api/repository"
	"github.com/line/line-bot-sdk-go/linebot"
)

func ProcessInputIngredient(ctx context.Context, bot *linebot.Client, events []*linebot.Event, lineUserMsg repository.LineUserMsg, chatSession *entity.ChatSession, store repository.ChatSessionRepository) error {
	recipeInput := entity.RecipeInputReq{
		MenuCategory: chatSession.MenuCategory,
		Ingredients:  lineUserMsg.Msg,
	}
	if err := repository.PushMsgToLine(bot, lineUserMsg.UserID, "レシピを考え中です…🍳\n少しだけお待ちください！"); err != nil {
		log.Printf("failed to send progress message: %v", err)
	}
	recipe, err := SuggestRecipe(ctx, recipeInput)
	if errors.Is(err, ErrInvalidIngredients) {
		return repository.ReplyMsgToLine(bot, events, fmt.Sprintf("食材は%d文字以内で教えてください🙏", maxIngredientsLength))
	}
	if err != nil {
		return err
	}

	// Recipe構造体をLINE用の文字列にフォーマットする
	replyMsg := formatRecipeForLine(recipe)
	err = repository.ReplyMsgToLine(bot, events, replyMsg)
	if err != nil {
		return err
	}
	return store.Delete(lineUserMsg.UserID)
}

// formatRecipeForLine は、Recipe構造体をLINEメッセージ用の整形済み文字列に変換します。
func formatRecipeForLine(recipe entity.RecipeInputResp) string {
	if recipe.IsTempered {
		return "ごめんなさい、その内容ではレシピを提案できません。\n使いたい食材を教えてください🥕"
	}
	// レシピが生成できなかった場合やエラーの場合は、サマリーメッセージのみを返す
	if recipe.Title == "提案できません" || recipe.Title == "無効な入力です" || recipe.Title == "エラー" {
		return recipe.Summary
	}

	var builder strings.Builder
	fmt.Fprintf(&builder, "今日のレシピは「%s」で決まり！\n\n", recipe.Title)

	if len(recipe.Ingredients) > 0 {
		builder.WriteString("【材料】\n")
		for _, ingredient := range recipe.Ingredients {
			fmt.Fprintf(&builder, "- %s\n", ingredient)
		}
		builder.WriteString("\n")
	}

	if len(recipe.Instructions) > 0 {
		builder.WriteString("【作り方】\n")
		for i, instruction := range recipe.Instructions {
			fmt.Fprintf(&builder, "%d. %s\n", i+1, instruction)
		}
		builder.WriteString("\n")
	}

	if recipe.Summary != "" {
		fmt.Fprintf(&builder, "【ポイント】\n%s\n", recipe.Summary)
	}

	return builder.String()
}
