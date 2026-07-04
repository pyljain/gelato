package library

import (
	"context"
	"fmt"
	"gelato/pkg/store"

	"github.com/urfave/cli/v3"
)

func Create(s store.Store) cli.ActionFunc {
	return func(ctx context.Context, c *cli.Command) error {
		name := c.String("name")
		err := s.CreateLibrary(ctx, name)
		if err != nil {
			return err
		}

		fmt.Printf("Library %s created\n", name)
		return nil
	}
}
