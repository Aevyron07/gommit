package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/fatih/color"
	"github.com/jagadeesh-2006/gommit/internals/ai"
)

func chooseModel(provider string, p ai.Provider) (string, bool) {
	color.Cyan("Fetching models for %s...", provider)
	models, err := p.FetchModels()
	if err != nil {
		color.Yellow("Live model discovery failed: %v", err)
	}

	if len(models) == 0 {
		color.Yellow("No usable models were returned. You can enter a model ID manually.")
		color.White("Model ID (blank to cancel): ")
		var model string
		if _, scanErr := fmt.Scanln(&model); scanErr != nil {
			return "", false
		}
		model = strings.TrimSpace(model)
		return model, model != ""
	}

	color.Blue("Available models:")
	for i, model := range models {
		color.Blue("%d. %s", i+1, model)
	}
	color.White("Select a number, or [m] enter model ID manually: ")
	var choice string
	if _, scanErr := fmt.Scanln(&choice); scanErr != nil {
		return "", false
	}
	if strings.EqualFold(choice, "m") {
		color.White("Model ID (blank to cancel): ")
		var model string
		if _, scanErr := fmt.Scanln(&model); scanErr != nil {
			return "", false
		}
		model = strings.TrimSpace(model)
		return model, model != ""
	}

	index, parseErr := strconv.Atoi(choice)
	if parseErr != nil || index < 1 || index > len(models) {
		color.Red("Invalid model selection.")
		return "", false
	}
	return models[index-1], true
}
