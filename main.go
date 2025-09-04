package main

import (
	"context"
	"fmt"
	"log"

	"github.com/tmc/langchaingo/embeddings"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/ollama"
	"github.com/tmc/langchaingo/vectorstores"
	"github.com/tmc/langchaingo/vectorstores/weaviate"
)

func main() {
	ctx := context.Background()

	llm, err := ollama.New(
		ollama.WithModel("hf.co/unsloth/gemma-3-1b-it-GGUF:Q4_K_M"),
	)
	if err != nil {
		log.Fatal(err)
	}

	embeddingModel, err := ollama.New(ollama.WithModel("mxbai-embed-large"))
	if err != nil {
		log.Fatal(err)
	}

	embedder, err := embeddings.NewEmbedder(embeddingModel)
	if err != nil {
		log.Fatal(err)
	}

	store, err := weaviate.New(
		weaviate.WithEmbedder(embedder),
		weaviate.WithScheme("http"),
		weaviate.WithHost("localhost:8080"),
		weaviate.WithIndexName("Documents"),
	)
	if err != nil {
		log.Fatal(err)
	}

	// fileNames, err := filepath.Glob("docs/*.md")

	// if err != nil {
	// 	log.Fatal(err)
	// }

	// for index, fileName := range fileNames {
	// 	fmt.Println("File: ", index)
	// 	file, err := os.Open(fileName)
	// 	if err != nil {
	// 		log.Fatal(err)
	// 	}
	// 	loadedDocs := documentloaders.NewText(file)
	// 	split := textsplitter.NewMarkdownTextSplitter(
	// 		textsplitter.WithCodeBlocks(true),
	// 	)

	// 	docs, err := loadedDocs.LoadAndSplit(context.Background(), split)
	// 	if err != nil {
	// 		log.Fatal(err, docs)
	// 	}

	// 	_, err = store.AddDocuments(ctx, docs)
	// 	if err != nil {
	// 		log.Fatal(err)
	// 	}
	// }

	query := "How to switch between files in Lazyvim?"
	results, err := store.SimilaritySearch(ctx, query, 30, vectorstores.WithScoreThreshold(0.80))
	if err != nil {
		log.Fatal(err)
	}

	var contextText string
	for _, doc := range results {
		contextText += doc.PageContent
	}

	content := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeSystem,
			"You are an assistant for question-answering tasks. "+
				"Use the following context to answer the question. "+
				"If the information is not in the context, just say you don't know"),
		llms.TextParts(llms.ChatMessageTypeGeneric, "Context: "+contextText),
		llms.TextParts(llms.ChatMessageTypeHuman, query),
	}

	if len(results) > 0 {
		_, err := llm.GenerateContent(
			ctx,
			content,
			llms.WithStreamingFunc(func(ctx context.Context, chunk []byte) error {
				fmt.Print(string(chunk))
				return nil
			}),
		)
		fmt.Println()
		if err != nil {
			log.Fatal(err)
		}
	} else {
		fmt.Println("There is no such information in the context")
	}

}
