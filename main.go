package main

import (
	"context"
	"fmt"
	"gelato/pkg/commands/library"
	"gelato/pkg/store"
	"log"
	"os"

	"github.com/urfave/cli/v3"
)

func main() {

	db, err := store.NewSqlite("./gelato.db")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to initialize database", err)
		os.Exit(1)
	}

	cmd := &cli.Command{
		Name:  "gelato",
		Usage: "Work with files",
		Commands: []*cli.Command{
			{
				Name: "lib",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:     "name",
						Usage:    "Name of the library",
						Required: true,
					},
				},
				Commands: []*cli.Command{
					{
						Name:   "create",
						Action: library.Create(db),
					},
					{
						Name:   "delete",
						Action: library.Delete(db),
					},
					{
						Name:   "add",
						Action: library.AddFile(db),
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "path",
								Usage:    "Path to the file or folder to add",
								Required: true,
							},
						},
					},
				},
			},
			{
				Name: "space",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:     "name",
						Usage:    "Name of the space to create",
						Required: true,
					},
				},
				Commands: []*cli.Command{
					{
						Name: "create",
					},
					{
						Name: "delete",
					},
					{
						Name: "add",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:     "library",
								Usage:    "Name of the library to add to the space",
								Required: true,
							},
						},
					},
				},
			},
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}

/*
./gelato space create --name="myspace"
./gelato space delete --name="myspace"
./gelato space add --library="mylib" --name="myspace"

./gelato lib create --name="mylib"
./gelato lib add ./myfile.pdf
./gelato lib delete ./myfile.pdf
*/
