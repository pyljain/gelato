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
	"strings"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/googlegenai"
)

var systemInstruction string

//go:embed okf-spec.md
var okfFormat string

func GenerateWiki(ctx context.Context, filePaths []string, wikiDir string) error {

	_ = os.MkdirAll(wikiDir, os.ModePerm)

	systemInstruction = fmt.Sprintf(`
	You are an AI that maintains a Wiki. You must generate the Wiki in the OKF format described below. 
	The aim is to create a navigable Wiki that may be read by other AIs or humans to quick and effectively search through the content that the Wiki is 
	created for.

	OKF Format
	-----------
	%s`, okfFormat)

	parts := []*ai.Part{
		ai.NewTextPart("Could you please generate / update the Wiki based on the files attached"),
	}

	for _, path := range filePaths {
		bytes, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		log.Printf("Read file: %s", path)

		parts = append(parts,
			ai.NewMediaPart("application/pdf", "data:application/pdf;base64,"+base64.StdEncoding.EncodeToString(bytes)),
		)
	}

	// g := genkit.Init(ctx, genkit.WithPlugins(&googlegenai.GoogleAI{}))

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

	readFile := genkit.DefineTool(
		g, "read_file", "Read a file in the Wiki",
		func(ctx *ai.ToolContext, input ReadFileInput) (string, error) {
			path := input.FilePath
			fullPath := filepath.Join(wikiDir, path)
			bytes, err := os.ReadFile(fullPath)
			if err != nil {
				return err.Error(), nil
			}
			return string(bytes), nil
		})

	createFile := genkit.DefineTool(
		g, "create_file", "Create a file in the Wiki",
		func(ctx *ai.ToolContext, input CreateFileInput) (string, error) {
			path := input.FilePath
			log.Printf("create_file: path provided by the model %s", path)
			fullPath := filepath.Join(wikiDir, path)
			err := os.WriteFile(fullPath, []byte(input.Contents), os.ModePerm)
			if err != nil {
				return err.Error(), nil
			}

			return "File written successfully", nil
		})

	editFile := genkit.DefineTool(
		g, "edit_file", "Edit a file in the Wiki by replacing a string with new content",
		func(ctx *ai.ToolContext, input EditFileInput) (string, error) {
			log.Printf("edit_file: path provided by the model %s", input.FilePath)
			path := input.FilePath
			fullPath := filepath.Join(wikiDir, path)
			fileBytes, err := os.ReadFile(fullPath)
			if err != nil {
				return err.Error(), nil
			}

			modifiedFileContent := strings.Replace(string(fileBytes), input.OldString, input.NewString, -1)
			err = os.WriteFile(fullPath, []byte(modifiedFileContent), os.ModePerm)
			if err != nil {
				return err.Error(), nil
			}

			return "File updated successfully", nil
		})

	createDir := genkit.DefineTool(
		g, "create_dir", "Create a directory for content to organise the Wiki. Call this before you create a file in a directory.",
		func(ctx *ai.ToolContext, input CreateDirInput) (string, error) {
			log.Printf("create_dir: path provided by the model %s", input.DirName)
			fullPath := filepath.Join(wikiDir, input.DirName)
			res, err := exec.Command("mkdir", fullPath).CombinedOutput()
			if err != nil {
				return "", err
			}

			return fmt.Sprintf("%s", res), nil
		})

	model := googlegenai.VertexAIModel(g, "gemini-3.1-pro-preview")

	response, err := genkit.Generate(ctx, g,
		ai.WithSystem(systemInstruction),
		ai.WithMessages(ai.NewUserMessage(parts...)),
		// ai.WithPrompt("Could you please generate / update the Wiki based on the files attached"),
		ai.WithModel(model),
		ai.WithTools(listFiles, readFile, createFile, editFile, createDir),
		ai.WithMaxTurns(10), // Limit the number of back-and-forth turns
	)
	if err != nil {
		log.Printf("Error occured requesting AI response %s", err)
		return err
	}

	log.Printf("Wiki creation / update complete %s", response.Text())
	return nil
}

type ListFilesInput struct{}
type ReadFileInput struct {
	FilePath string
}

type CreateFileInput struct {
	FilePath string
	Contents string
}

type EditFileInput struct {
	FilePath  string
	OldString string
	NewString string
}

type CreateDirInput struct {
	DirName string
}
