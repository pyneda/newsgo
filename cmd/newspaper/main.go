package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/pyneda/newsgo"
)

func main() {
	jsonOutput := flag.Bool("json", false, "output as JSON")
	textOnly := flag.Bool("text", false, "output text only")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: newspaper [options] <url>")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Options:")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(1)
	}

	url := flag.Arg(0)

	article, err := newsgo.Parse(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if *textOnly {
		fmt.Println(article.Text)
		return
	}

	if *jsonOutput {
		out, _ := json.MarshalIndent(map[string]interface{}{
			"title":       article.Title,
			"authors":     article.Authors,
			"date":        article.PublishDate,
			"text":        article.Text,
			"paragraphs":  article.Paragraphs,
			"url":         article.URL,
			"canonical":   article.Canonical,
			"description": article.Description,
			"keywords":    article.Keywords,
			"top_image":   article.TopImage,
			"language":    article.Language,
		}, "", "  ")
		fmt.Println(string(out))
		return
	}

	fmt.Printf("Title: %s\n", article.Title)
	fmt.Printf("Authors: %v\n", article.Authors)
	fmt.Printf("Date: %s\n", article.PublishDate)
	fmt.Printf("URL: %s\n", article.URL)
	fmt.Println()
	fmt.Println(article.Text)
}
