package library

import (
	"context"
	"gelato/pkg/agents"
	"gelato/pkg/store"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"

	"github.com/urfave/cli/v3"
)

const wikiRoot = "wiki"

func AddFile(s store.Store) cli.ActionFunc {
	return func(ctx context.Context, c *cli.Command) error {
		libraryName := c.String("name")
		inputPath := c.String("path")
		filepaths := []string{}

		log.Printf("Input path received %s", inputPath)

		stat, err := os.Stat(inputPath)
		if err != nil {
			return err
		}

		if stat.IsDir() {

			// Add library details into a relational database
			err := filepath.Walk(inputPath, func(path string, info fs.FileInfo, err error) error {
				if err != nil {
					return err
				}

				if info.IsDir() {
					return nil
				}

				err = s.AddFileToLibrary(ctx, path, libraryName)
				if err != nil {
					return err
				}

				filepaths = append(filepaths, path)

				return nil
			})
			if err != nil {
				return err
			}
		} else {
			err := s.AddFileToLibrary(ctx, inputPath, libraryName)
			if err != nil {
				return err
			}

			filepaths = append(filepaths, inputPath)
		}

		libraryWikiDir := path.Join(wikiRoot, libraryName)
		err = agents.GenerateWiki(ctx, filepaths, libraryWikiDir)
		if err != nil {
			return err
		}

		return nil
	}
}
