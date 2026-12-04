package main

import (
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/soulteary/github-readme-stats/internal/api"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		// .env file is optional
		log.Println("No .env file found, using environment variables")
	}

	// Check if running in CLI mode
	if len(os.Args) > 1 {
		if err := runCLI(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Set Gin mode
	if os.Getenv("NODE_ENV") == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Create Gin router
	r := gin.Default()

	// API routes
	apiGroup := r.Group("/api")
	{
		apiGroup.GET("/", api.StatsHandler)
		apiGroup.GET("/pin", api.PinHandler)
		apiGroup.GET("/top-langs", api.TopLangsHandler)
		apiGroup.GET("/gist", api.GistHandler)
		apiGroup.GET("/wakatime", api.WakaTimeHandler)
	}

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "9000"
	}

	// Start server
	addr := fmt.Sprintf("0.0.0.0:%s", port)
	log.Printf("Server running on port %s", port)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}

type cliOptions struct {
	params     map[string]string
	outputPath string
	cardType   string
}

func runCLI() error {
	args := os.Args[1:]
	if len(args) > 0 {
		switch args[0] {
		case "-h", "--help", "help":
			printUsage()
			return nil
		}
	}
	options, err := parseCLIOptions(args)
	if err != nil {
		return err
	}
	// Generate card based on type
	switch options.cardType {
	case "stats":
		return api.GenerateStatsCard(options.params, options.outputPath)
	case "pin":
		return api.GeneratePinCard(options.params, options.outputPath)
	case "top-langs":
		return api.GenerateTopLangsCard(options.params, options.outputPath)
	case "gist":
		return api.GenerateGistCard(options.params, options.outputPath)
	case "wakatime":
		return api.GenerateWakaTimeCard(options.params, options.outputPath)
	default:
		return fmt.Errorf("unknown card type: %s (options: stats, pin, top-langs, gist, wakatime)", options.cardType)
	}
}

func parseCLIOptions(args []string) (cliOptions, error) {
	if len(args) > 0 {
		first := args[0]
		if strings.HasPrefix(first, "/api") {
			return parseCLIURL(first, args[1:])
		}
	}
	return parseCLIFlags(args)
}

func parseCLIURL(path string, args []string) (cliOptions, error) {
	parsedURL, err := url.Parse(path)
	if err != nil {
		return cliOptions{}, fmt.Errorf("invalid URL: %v", err)
	}
	options := cliOptions{params: make(map[string]string)}
	switch parsedURL.Path {
	case "/api", "/api/":
		options.cardType = "stats"
	case "/api/pin":
		options.cardType = "pin"
	case "/api/top-langs":
		options.cardType = "top-langs"
	case "/api/gist":
		options.cardType = "gist"
	case "/api/wakatime":
		options.cardType = "wakatime"
	default:
		return cliOptions{}, fmt.Errorf("unknown API path: %s", parsedURL.Path)
	}
	for key, values := range parsedURL.Query() {
		if len(values) > 0 {
			options.params[key] = values[0]
		}
	}

	flagSet := flag.NewFlagSet("", flag.ContinueOnError)
	flagSet.StringVar(&options.outputPath, "output", "", "Output file path (default: stdout)")
	// The URL form uses the flag parser for the optional output argument.
	_ = flagSet.Parse(args)
	return options, nil
}

func parseCLIFlags(args []string) (cliOptions, error) {
	options := cliOptions{params: make(map[string]string)}
	for i := 0; i < len(args); i++ {
		arg, ok := strings.CutPrefix(args[i], "--")
		if !ok {
			if strings.HasPrefix(args[i], "-") {
				continue
			}
			return cliOptions{}, fmt.Errorf("unexpected positional argument: %s (use --key=value format)", args[i])
		}
		key, value, assigned := strings.Cut(arg, "=")
		if !assigned {
			value = "true"
			switch key {
			case "output", "type":
				if i+1 >= len(args) {
					continue
				}
				i++
				value = args[i]
			default:
				if i+1 < len(args) && !strings.HasPrefix(args[i+1], "--") {
					i++
					value = args[i]
				}
			}
		}
		switch key {
		case "output":
			options.outputPath = value
		case "type":
			options.cardType = value
		default:
			options.params[key] = value
		}
	}
	if options.cardType == "" {
		return cliOptions{}, fmt.Errorf("--type is required (options: stats, pin, top-langs, gist, wakatime)")
	}
	return options, nil
}

func printUsage() {
	fmt.Fprintf(os.Stderr, `Usage:
  %s [OPTIONS]                    # Start HTTP server
  %s "/api?username=xxx&..."     # Generate card from URL
  %s --type=TYPE [OPTIONS]        # Generate card with flags

URL Format:
  /api?username=xxx&theme=dark
  /api/pin?username=xxx&repo=xxx
  /api/top-langs?username=xxx
  /api/gist?id=xxx
  /api/wakatime?username=xxx

Flag Format:
  --type=TYPE                     # Card type (required): stats, pin, top-langs, gist, wakatime
  --output=FILE                   # Output file path (default: stdout)
  --username=USER                 # GitHub username
  --theme=THEME                   # Theme name
  [other parameters...]           # Any other API parameters

Examples:
  %s "/api?username=anuraghazra&hide=contribs,prs" --output=stats.svg
  %s --type=stats --username=soulteary --theme=dark --output=stats.svg
  %s --type=pin --username=soulteary --repo=github-readme-stats
  %s "/api/top-langs?username=soulteary&theme=dark"

`, os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0], os.Args[0])
}
