package cli

import (
	"github.com/spf13/cobra"
	"github.com/tamnd/atcoder-cli/atcoder"
)

func (a *App) problemsCmd() *cobra.Command {
	var (
		difficulty string
		contest    string
	)
	cmd := &cobra.Command{
		Use:   "problems",
		Short: "List AtCoder problems, newest contest first",
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(20)
			a.progressf("fetching problems...")
			opts := atcoder.ProblemsOptions{
				Difficulty: difficulty,
				Contest:    contest,
				Limit:      n,
			}
			problems, err := a.client.Problems(cmd.Context(), opts)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(problems, len(problems))
		},
	}
	cmd.Flags().StringVarP(&difficulty, "difficulty", "d", "", "difficulty tier: low (0-999), mid (1000-1999), high (2000+)")
	cmd.Flags().StringVarP(&contest, "contest", "c", "", "contest prefix filter: abc, arc, agc, or any string")
	return cmd
}
