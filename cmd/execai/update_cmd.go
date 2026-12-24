package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/velesbsdllc/agent-vbai/internal/i18n"
	"github.com/velesbsdllc/agent-vbai/internal/selfupdate"
)

// newUpdateCmd — execai update: the running program is replaced with the
// current release (internal/selfupdate has the rules). The window's button
// does the same.
func newUpdateCmd() *cobra.Command {
	prev := i18n.Locale()
	setCLILocale()
	defer i18n.SetLocale(prev)

	var check, user bool
	cmd := &cobra.Command{
		Use:     "update",
		Aliases: []string{"upgrade"},
		Short:   i18n.T("update.cmd.short"),
		Long:    i18n.T("update.cmd.long"),
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			setCLILocale()
			u, err := selfupdate.New(version)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if check {
				return updateCheck(cmd.Context(), out, u)
			}
			return updateRun(cmd.Context(), out, u, user, term.IsTerminal(int(os.Stdout.Fd())))
		},
	}
	cmd.Flags().BoolVar(&check, "check", false, i18n.T("update.flag.check"))
	cmd.Flags().BoolVar(&user, "user", false, i18n.T("update.flag.user"))
	cmd.MarkFlagsMutuallyExclusive("check", "user")
	return cmd
}

// updateCheck — execai update --check: the versions, and nothing is changed.
func updateCheck(ctx context.Context, out io.Writer, u *selfupdate.Updater) error {
	st, err := u.Check(ctx)
	fmt.Fprintln(out, i18n.Tf("update.check.running", st.OnDisk, st.Target))
	if err != nil {
		return errors.New(selfupdate.Message(err))
	}
	fmt.Fprintln(out, i18n.Tf("update.check.latest", st.Latest))
	if !st.Available && (st.Place == selfupdate.PlaceOwn || st.Place == selfupdate.PlaceNoAccess) {
		fmt.Fprintln(out, i18n.T("update.check.none"))
		return nil
	}
	switch st.Place {
	case selfupdate.PlaceOwn:
		if st.Available {
			fmt.Fprintln(out, i18n.T("update.check.how"))
		}
	case selfupdate.PlaceNoAccess:
		if st.Available {
			fmt.Fprintln(out, selfupdate.PlaceText(st.Place, st.TargetDir()))
			fmt.Fprintln(out, i18n.Tf("update.howUser", st.UserTarget))
		}
	default:
		fmt.Fprintln(out, selfupdate.PlaceText(st.Place, ""))
	}
	return nil
}

func updateRun(ctx context.Context, out io.Writer, u *selfupdate.Updater, user, tty bool) error {
	last, shown := selfupdate.Step(""), int64(-1)
	line := false // the percent line is open
	res, err := u.Apply(ctx, user, func(step selfupdate.Step, done, total int64) {
		if step != last {
			if line {
				fmt.Fprintln(out)
				line = false
			}
			last = step
			if step != selfupdate.StepDownload || !tty || total == 0 {
				fmt.Fprintln(out, i18n.T("update.step."+string(step)))
			}
		}
		if step == selfupdate.StepDownload && tty && total > 0 {
			if pct := done * 100 / total; pct != shown {
				shown, line = pct, true
				fmt.Fprintf(out, "\r%s %d%%", i18n.T("update.step.download"), pct)
			}
		}
	})
	if line {
		fmt.Fprintln(out)
	}
	if err != nil {
		msg := selfupdate.Message(err)
		var denied *selfupdate.NoAccessError
		if errors.As(err, &denied) && !user {
			if st := u.Local(ctx); st.UserTarget != "" {
				msg += "\n" + i18n.Tf("update.howUser", st.UserTarget)
			}
		}
		return errors.New(msg)
	}
	if res.Changed {
		fmt.Fprintln(out, i18n.Tf("update.done", res.To, res.Target))
		fmt.Fprintln(out, i18n.T("update.running"))
	} else {
		fmt.Fprintln(out, i18n.Tf("update.already", res.To, res.Target))
	}
	if note := selfupdate.PathNote(res); note != "" {
		fmt.Fprintln(out, note)
	}
	return nil
}
