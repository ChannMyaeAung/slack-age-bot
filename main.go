package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
	slacker "github.com/shomali11/slacker/v2"
)

func main(){
	// Load environment variables from .env file
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: Error loading .env file:", err)
	}

	// Check if required environment variables are set
	botToken := os.Getenv("SLACK_BOT_TOKEN")
	appToken := os.Getenv("SLACK_APP_TOKEN")
	
	if botToken == "" {
		log.Fatal("SLACK_BOT_TOKEN environment variable is required")
	}
	if appToken == "" {
		log.Fatal("SLACK_APP_TOKEN environment variable is required")
	}

	bot := slacker.NewClient(botToken, appToken)

	bot.AddCommand(&slacker.CommandDefinition{
		Command:     "my yob is <year>",
		Description: "yob calculator",
		Examples:    []string{"my yob is 1999"},
		Handler: func(ctx *slacker.CommandContext) {
			year := ctx.Request().Param("year")
			yob, err := strconv.Atoi(year)
			if err != nil {
				ctx.Response().Reply("Please provide a valid year")
				return
			}
			age := time.Now().Year() - yob
			userName := ctx.Event().UserID

			if userName == "" {
				userName = ctx.Event().UserProfile.DisplayNameNormalized
			}
			ctx.Response().Reply(fmt.Sprintf("<@%s> You are %d years old", userName, age))
		},
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	err = bot.Listen(ctx)
	if err != nil {
		log.Fatal(err)
	}
}
