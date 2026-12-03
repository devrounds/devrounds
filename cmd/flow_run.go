package cmd

import (
	"bufio"
	"fmt"
	"os"

	"github.com/devrounds/devrounds/internal/flow"
	"github.com/spf13/cobra"
)

var (
	runDry bool
	runYes bool
)

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func printPlan(w flow.Workflow, dir string, risky map[int]bool) {
	fmt.Printf("Workflow: %s\n", w.Name)
	fmt.Printf("Folder:   %s\n", dir)
	if w.Shell != "" {
		fmt.Printf("Shell:    %s\n", w.Shell)
	}
	fmt.Println("Steps:")
	for i, s := range w.Steps {
		mark := ""
		if risky[i] {
			mark = "   <-- destructive or risky"
		}
		fmt.Printf("  %d. %s%s\n", i+1, s, mark)
	}
}

var flowRunCmd = &cobra.Command{
	Use:   "run <name>",
	Short: "Run a saved workflow (shows the steps and asks first)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		w, err := flow.LoadWorkflow(args[0])
		if err != nil {
			flowFail("%v", err)
		}
		dir := w.Dir
		if dir == "" {
			dir, _ = os.Getwd()
		}
		idx := flow.RiskySteps(w.Steps)
		riskyAt := map[int]bool{}
		for _, i := range idx {
			riskyAt[i] = true
		}
		printPlan(w, dir, riskyAt)

		if runDry {
			fmt.Println("\nDry run: nothing was executed.")
			return
		}

		approval, err := flow.ApprovalFor(len(idx), runYes, isTerminal(os.Stdin))
		if err != nil {
			flowFail("%v", err)
		}
		switch approval {
		case flow.ApprovalTyped:
			fmt.Printf("\n%d step(s) above are destructive or risky. Type the workflow name (%s) to run it: ", len(idx), w.Name)
			line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
			if !flow.CheckTyped(line, w.Name) {
				fmt.Println("Cancelled.")
				return
			}
		case flow.ApprovalYesNo:
			if !ask(fmt.Sprintf("\nRun these %d steps? [y/N] ", len(w.Steps))) {
				fmt.Println("Cancelled.")
				return
			}
		}

		fmt.Println()
		res, err := flow.Run(w, dir, os.Stdin, os.Stdout, os.Stderr)
		if err != nil {
			flowFail("%v", err)
		}
		if res.Failed > 0 {
			fmt.Fprintf(os.Stderr, "\nStep %d of %d failed with exit code %d. Stopped; %d step(s) were not run.\n",
				res.Failed, len(w.Steps), res.ExitCode, len(w.Steps)-res.Failed)
			os.Exit(res.ExitCode)
		}
		fmt.Printf("\nDone: all %d steps succeeded.\n", res.Ran)
	},
}

func init() {
	flowRunCmd.Flags().BoolVar(&runDry, "dry-run", false, "show what would run and run nothing")
	flowRunCmd.Flags().BoolVar(&runYes, "yes", false, "skip the yes/no question (never skips the check for destructive steps)")
	flowCmd.AddCommand(flowRunCmd)
}
