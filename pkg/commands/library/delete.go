package library

import (
	"context"
	"fmt"
	"gelato/pkg/store"

	"github.com/urfave/cli/v3"
)

func Delete(s store.Store) cli.ActionFunc {
	return func(ctx context.Context, c *cli.Command) error {
		name := c.String("name")
		err := s.DeleteLibrary(ctx, name)
		if err != nil {
			return err
		}

		fmt.Printf("Library %s deleted\n", name)
		return nil
	}
}
