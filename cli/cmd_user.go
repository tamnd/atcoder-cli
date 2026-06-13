package cli

import (
	"github.com/spf13/cobra"
	"github.com/tamnd/atcoder-cli/atcoder"
)

func (a *App) userCmd() *cobra.Command {
	var submissions bool
	cmd := &cobra.Command{
		Use:   "user <handle>",
		Short: "Show an AtCoder user's AC rank and submissions",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			handle := args[0]
			a.progressf("fetching user %q...", handle)
			ur, err := a.client.UserACRank(cmd.Context(), handle)
			if err != nil {
				return mapFetchErr(err)
			}
			if err := a.render([]atcoder.UserRank{ur}); err != nil {
				return err
			}
			if submissions {
				n := a.effectiveLimit(10)
				a.progressf("fetching submissions...")
				subs, err := a.client.UserSubmissions(cmd.Context(), handle, 1)
				if err != nil {
					return mapFetchErr(err)
				}
				if n > 0 && n < len(subs) {
					subs = subs[:n]
				}
				return a.render(subs)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&submissions, "submissions", false, "also list recent submissions")
	return cmd
}
