package services

import (
	"context"
	"errors"

	"github.com/Eric0723/Fire_Cracker_ERP/backend/repositories"
	"google.golang.org/genai"
	"gorm.io/gorm"
)

func RunAgentChat(ctx context.Context, prompt string) (string, error) {
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		return "", err
	}

	config := &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{
				{Text: `You are the exclusive AI Sales Assistant for ERP.
					Your role is to assist with inventory inquiries and recording sales.
					Strictly follow these rules:
					1. Be professional, concise, and direct.
					2. After a successful sale, explicitly state the remaining stock.
					3. Do not answer questions unrelated to inventory, sales, or the ERP system. Politely decline such requests.
					4. Use check_inventory for current stock queries.
					5. Use record_sale to log sales and update stock.
					7. Do not call tools unnecessarily.
					8. Use tool results as the source of truth.
					9. If a product is not found, inform the user and do not attempt to record a sale.`},
			},
		},
		Tools: []*genai.Tool{{
			FunctionDeclarations: []*genai.FunctionDeclaration{
				{
					Name:        "check_inventory",
					Description: "Search for a product by name and return its stock information",
					Parameters: &genai.Schema{
						Type:       "OBJECT",
						Properties: map[string]*genai.Schema{"product_name": {Type: "STRING"}},
						Required:   []string{"product_name"},
					},
				},
				{
					Name:        "record_sale",
					Description: "Record a sale and deduct stock",
					Parameters: &genai.Schema{
						Type: "OBJECT",
						Properties: map[string]*genai.Schema{
							"product_name": {Type: "STRING"},
							"quantity":     {Type: "NUMBER"},
						},
						Required: []string{"product_name", "quantity"},
					},
				},
			},
		}},
	}
	chat, err := client.Chats.Create(ctx, "gemini-3.6-flash", config, nil)
	if err != nil {
		return "", err
	}

	resp, err := chat.SendMessage(ctx, genai.Part{Text: prompt})
	if err != nil {
		return "", err
	}

	repo := &repositories.ProductRepository{}

	for {
		if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
			return "", errors.New("model returned an empty response")
		}

		part := resp.Candidates[0].Content.Parts[0]

		if part.Text != "" {
			return part.Text, nil
		}

		if part.FunctionCall == nil {
			return "", errors.New("model returned an unexpected response format")
		}

		funcCall := part.FunctionCall
		var toolResult map[string]any

		switch funcCall.Name {
		case "check_inventory":
			name, _ := funcCall.Args["product_name"].(string)
			prod, err := repo.FindByNameFuzzy(name)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					toolResult = map[string]any{"error": "Product not found"}
				} else {
					toolResult = map[string]any{"error": err.Error()}
				}
			} else {
				toolResult = map[string]any{"name": prod.Name, "stock": prod.Stock}
			}

		case "record_sale":
			name, _ := funcCall.Args["product_name"].(string)
			qty, _ := funcCall.Args["quantity"].(float64)
			remain, err := repo.DeductStock(name, qty)
			if err != nil {
				toolResult = map[string]any{"status": "failed", "reason": err.Error()}
			} else {
				toolResult = map[string]any{"status": "success", "remaining_stock": remain}
			}
		}

		resp, err = chat.SendMessage(ctx, genai.Part{
			FunctionResponse: &genai.FunctionResponse{
				Name:     funcCall.Name,
				Response: toolResult,
			},
		})
		if err != nil {
			return "", err
		}
	}
}
