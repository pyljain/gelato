package agents

import (
	"context"
	_ "embed"
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/googlegenai"
)

func Converse(ctx context.Context, query string, wikiDir string) error {

	// _ = os.MkdirAll(wikiDir, os.ModePerm)

	systemInstruction := fmt.Sprintf(`
	You are an AI with deep expertise in conversing with users and responding to their questions. You are adept at navigating the Wiki you have access to
	and you use that to quickly find relevant responses to questions and conversations. You know when to use the Wiki, and when to tap into your own knowledge. You
	are also very adept at letting users know that what they may have asked for isn't present in the knowledge files you have access to when that is the case.
	The Wiki is organised in the OKF format, which is also accessible to you for reference.

	OKF Format
	-----------
	%s`, okfFormat)

	parts := []*ai.Part{
		ai.NewTextPart(query),
	}

	g := genkit.Init(ctx,
		genkit.WithPlugins(
			&googlegenai.VertexAI{ProjectID: "spatnaik-a11cc4ab", Location: "global"},
		),
	)

	listFiles := genkit.DefineTool(
		g, "list_files", "List a set of files in Wiki",
		func(ctx *ai.ToolContext, input ListFilesInput) (string, error) {
			cmd := exec.Command("tree")
			cmd.Dir = wikiDir
			res, err := cmd.CombinedOutput()
			if err != nil {
				log.Printf("Error is %s", res)
				return "", err
			}

			return fmt.Sprintf("%s", res), nil
		})

	readFileInWiki := genkit.DefineTool(
		g, "read_file_in_wiki", "Read an OKF markdown in the Wiki",
		func(ctx *ai.ToolContext, input ReadFileInput) (string, error) {
			path := input.FilePath
			fullPath := filepath.Join(wikiDir, path)
			bytes, err := os.ReadFile(fullPath)
			if err != nil {
				return err.Error(), nil
			}
			return string(bytes), nil
		})

	readOriginalFile := genkit.DefineMultipartTool(
		g, "read_original_file", "Read the original file referenced in the Wiki",
		func(ctx *ai.ToolContext, input ReadFileInput) (*ai.MultipartToolResponse, error) {
			path := input.FilePath

			bytes, err := os.ReadFile(path)
			if err != nil {
				return &ai.MultipartToolResponse{
					Output: err.Error(),
				}, nil
			}
			return &ai.MultipartToolResponse{
				Output: fmt.Sprintf("Attached the contents of %q as a PDF.", path),
				Content: []*ai.Part{
					ai.NewMediaPart(
						"application/pdf",
						"data:application/pdf;base64,"+base64.StdEncoding.EncodeToString(bytes),
					),
				},
			}, nil
		})

	model := googlegenai.VertexAIModel(g, "gemini-3.1-pro-preview")

	response, err := genkit.Generate(ctx, g,
		ai.WithSystem(systemInstruction),
		ai.WithMessages(ai.NewUserMessage(parts...)),
		// ai.WithPrompt("Could you please generate / update the Wiki based on the files attached"),
		ai.WithModel(model),
		ai.WithTools(listFiles, readFileInWiki, readOriginalFile),
		ai.WithMaxTurns(10), // Limit the number of back-and-forth turns
	)
	if err != nil {
		log.Printf("Error occured requesting AI response %s", err)
		return err
	}

	log.Printf(response.Text())
	return nil
}
