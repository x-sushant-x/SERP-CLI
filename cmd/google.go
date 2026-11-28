package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/x-sushant-x/serp_cli/api"
	"github.com/x-sushant-x/serp_cli/models"
	"github.com/x-sushant-x/serp_cli/utils"
)

// googleCmd represents the google command
var googleCmd = &cobra.Command{
	Use:   "google",
	Short: "This command let's you do Google search directly inside your terminal.",
	Long:  `This command let's you do Google search directly inside your terminal.`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) != 2 {
			utils.InvalidCommandArgumentsGoogle()
			return
		}

		query := args[1]
		searchType := args[0]

		fmt.Println("Searching Google...")
		fmt.Println()

		resp, _ := api.CallGoogleAPI(query)

		switch searchType {
		case "ai_overview":
			processAIOverview(resp)
		case "knowledge_graph":
			processKnowledgeGraph(resp)
		default:
			panic("Unknown Action Type")
		}

	},
}

func init() {
	rootCmd.AddCommand(googleCmd)
}

func processAIOverview(resp *models.GoogleSearchResponse) {
	if len(resp.AiOverview.TextBlocks) == 0 {
		fmt.Println("AI Overview not available for this search")
		return
	}

	if resp.AiOverview.Error != "" {
		fmt.Println(resp.AiOverview.Error)
		return
	}

	for _, block := range resp.AiOverview.TextBlocks {
		if block.Type == "paragraph" {
			fmt.Println(block.Answer)
			continue
		}

		if block.Type == "header" {
			fmt.Println()
			fmt.Println("### " + block.Answer)
			fmt.Println()
			continue
		}

		if block.Type == "unordered_list" {
			for _, item := range block.Items {
				if item.Type == "paragraph" {
					fmt.Println("* " + item.Answer)
				}
			}
			continue
		}
	}
}

func processKnowledgeGraph(resp *models.GoogleSearchResponse) {
	if len(resp.KnowledgeGraph) == 0 {
		return
	}

	decoder := json.NewDecoder(bytes.NewReader(resp.KnowledgeGraph))

	_, err := decoder.Token()
	if err != nil {
		return
	}

	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return
		}

		key := token.(string)

		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return
		}

		if key == "kgmid" || key == "knowledge_graph_type" {
			continue
		}

		var strValue string
		if err := json.Unmarshal(value, &strValue); err == nil {
			fmt.Printf("%s: %s\n", utils.CapitalizeFirst(key), strValue)
		}
	}

	_, _ = decoder.Token()
}
