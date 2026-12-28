package main

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// maxTokens は、考える分と本文を合わせた出力の上限。
const maxTokens = 16000

type claude struct {
	client anthropic.Client
	model  string
	effort string
}

func newClaude(key, model, effort string) claude {
	return claude{anthropic.NewClient(option.WithAPIKey(key)), model, effort}
}

func (c claude) generate(ctx context.Context, p prompt) (output, error) {
	response, err := c.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     c.model,
		MaxTokens: maxTokens,
		System:    []anthropic.TextBlockParam{{Text: p.system}},
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(p.user))},
		OutputConfig: anthropic.OutputConfigParam{
			Effort: anthropic.OutputConfigEffort(c.effort),
			Format: anthropic.JSONOutputFormatParam{Schema: p.schema},
		},
	})
	if err != nil {
		return output{}, err
	}
	out := output{
		stop:         string(response.StopReason),
		inputTokens:  response.Usage.InputTokens,
		outputTokens: response.Usage.OutputTokens,
	}
	if response.StopReason == anthropic.StopReasonRefusal {
		out.detail = "分類=" + string(response.StopDetails.Category)
	}
	for _, block := range response.Content {
		if text, ok := block.AsAny().(anthropic.TextBlock); ok {
			out.text = text.Text
		}
	}
	return out, nil
}
