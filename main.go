package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/briandowns/spinner"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
	
	"github.com/katehonz/gocode/config"
	"github.com/katehonz/gocode/ollama"
	"github.com/katehonz/gocode/tools"
)

var (
	cfg          *config.Config
	headerColor  = color.New(color.FgCyan, color.Bold)
	errorColor   = color.New(color.FgRed)
	successColor = color.New(color.FgGreen)
	userColor    = color.New(color.FgYellow, color.Bold)
	aiColor      = color.New(color.FgMagenta, color.Bold)
)

func main() {
	cfg = config.New()
	
	var rootCmd = &cobra.Command{
		Use:   "gocode",
		Short: "A Go-based AI coding assistant",
		Long:  "GoCode - An intelligent CLI companion for developers using Ollama",
		Run:   runInteractive,
	}

	rootCmd.Flags().StringVar(&cfg.ModelName, "model", cfg.ModelName, "Ollama model to use")
	rootCmd.Flags().StringVar(&cfg.OllamaHost, "host", cfg.OllamaHost, "Ollama server host")
	rootCmd.Flags().StringVar(&cfg.OllamaPort, "port", cfg.OllamaPort, "Ollama server port")
	rootCmd.Flags().StringVar(&cfg.Language, "language", cfg.Language, "Response language (english, bulgarian, russian)")
	rootCmd.Flags().IntVar(&cfg.TimeoutSecs, "timeout", cfg.TimeoutSecs, "Request timeout in seconds")
	rootCmd.Flags().BoolVar(&cfg.Debug, "debug", cfg.Debug, "Enable debug mode")

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func runInteractive(cmd *cobra.Command, args []string) {
	// Update URL based on potentially changed host/port
	cfg.OllamaURL = "http://" + cfg.OllamaHost + ":" + cfg.OllamaPort
	
	client := ollama.NewClient(cfg.OllamaURL, cfg.TimeoutSecs)
	
	// Check Ollama connection
	s := spinner.New(spinner.CharSets[14], 100*time.Millisecond)
	s.Prefix = "🔌 Connecting to Ollama "
	s.Start()
	
	if err := client.CheckHealth(); err != nil {
		s.Stop()
		errorColor.Printf("❌ Failed to connect to Ollama at %s: %v\n", cfg.OllamaURL, err)
		os.Exit(1)
	}
	s.Stop()
	successColor.Println("✅ Connected to Ollama!")
	
	// Language selection if not set via flag
	if cfg.Language == "english" && !hasLanguageFlag() {
		cfg.Language = selectLanguage()
	}
	
	headerColor.Println("🦙 GoCode Interactive Session")
	fmt.Printf("🤖 Model: %s | 🌐 Server: %s:%s | 🌍 Language: %s | ⏱️ Timeout: %ds\n", cfg.ModelName, cfg.OllamaHost, cfg.OllamaPort, cfg.Language, cfg.TimeoutSecs)
	if cfg.Debug {
		fmt.Println("🐛 Debug mode: ON")
	}
	fmt.Println("💡 Type 'exit' to quit\n")

	scanner := bufio.NewScanner(os.Stdin)
	messages := []ollama.Message{}

	for {
		userColor.Print("👤 You: ")
		if !scanner.Scan() {
			break
		}

		input := scanner.Text()
		if input == "exit" {
			fmt.Println("👋 Goodbye!")
			break
		}

		// Add language prompt for first message
		if len(messages) == 0 {
			languagePrompt := getLanguagePrompt(cfg.Language)
			messages = append(messages, ollama.Message{
				Role:    "system",
				Content: languagePrompt,
			})
		}
		
		messages = append(messages, ollama.Message{
			Role:    "user",
			Content: input,
		})

		// Start spinner
		s := spinner.New(spinner.CharSets[35], 100*time.Millisecond)
		s.Prefix = "🤔 Thinking "
		s.Start()

		// Create request
		request := ollama.Request{
			Model:    cfg.ModelName,
			Messages: messages,
			Stream:   false,
		}
		
		// Add tools only if model supports them
		if cfg.SupportsTools() {
			request.Tools = convertTools(tools.GetAvailableTools())
		}

		response, err := client.Chat(request)
		s.Stop()
		
		if err != nil {
			errorColor.Printf("❌ Error: %v\n", err)
			continue
		}

		// Handle tool calls if any and if model supports tools
		if cfg.SupportsTools() && len(response.Message.ToolCalls) > 0 {
			fmt.Println("⚡ Executing tools...")
			for _, toolCall := range response.Message.ToolCalls {
				result := tools.ExecuteToolCall(convertToolCall(toolCall))
				fmt.Printf("  🔧 %s\n", toolCall.Function.Name)
				if result != "" {
					fmt.Printf("  %s\n", result)
				}
			}
			fmt.Println()
		}

		messages = append(messages, response.Message)
		aiColor.Print("🤖 Assistant: ")
		fmt.Printf("%s\n\n", response.Message.Content)
	}
}

// Helper functions to convert between package types
func convertTools(toolList []tools.Tool) []ollama.Tool {
	result := make([]ollama.Tool, len(toolList))
	for i, t := range toolList {
		result[i] = ollama.Tool{
			Type:     t.Type,
			Function: t.Function,
		}
	}
	return result
}

func convertToolCall(tc ollama.ToolCall) tools.ToolCall {
	return tools.ToolCall{
		ID:       tc.ID,
		Type:     tc.Type,
		Function: tc.Function,
	}
}

func selectLanguage() string {
	fmt.Println("\n🌍 Language Selection / Избор на език / Выбор языка")
	fmt.Println(strings.Repeat("=", 50))
	fmt.Println("1. English")
	fmt.Println("2. Български (Bulgarian)")
	fmt.Println("3. Русский (Russian)")
	fmt.Print("\nSelect language (1-3): ")
	
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		input := strings.TrimSpace(scanner.Text())
		switch input {
		case "1":
			return "english"
		case "2":
			return "bulgarian"
		case "3":
			return "russian"
		default:
			fmt.Println("Invalid choice, defaulting to English")
			return "english"
		}
	}
	return "english"
}

func hasLanguageFlag() bool {
	for _, arg := range os.Args {
		if strings.Contains(arg, "--language") || strings.Contains(arg, "-l") {
			return true
		}
	}
	return false
}

func getLanguagePrompt(language string) string {
	switch language {
	case "bulgarian":
		return "Please respond in Bulgarian. Always use Bulgarian language for all responses."
	case "russian":
		return "Please respond in Russian. Always use Russian language for all responses."
	default:
		return "Please respond in English."
	}
}