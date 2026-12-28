package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/mniak/bench/domain"
	"github.com/mniak/bench/lib/bench"
	"github.com/spf13/cobra"
)

var timeoutSeconds int32

var testCmd = &cobra.Command{
	Use:  "test [flags] -- <program> [<arguments>]",
	Args: cobra.ExactArgs(1),
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if timeoutSeconds <= 0 {
			return fmt.Errorf("--timeout must be a positive number of seconds")
		}
		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {
		testName, err := cmd.Flags().GetString("name")
		handle(err)

		input, err := cmd.Flags().GetString("input")
		handle(err)

		expectedOutput, err := cmd.Flags().GetString("output")
		handle(err)

		if testName != "" {
			fmt.Printf("Test %s running...\n", testName)
		} else {
			fmt.Println("Test running...")
		}

		t := domain.Test{
			Program:        args[0],
			Input:          input,
			ExpectedOutput: expectedOutput,
		}
		handle(runTest(t, testName))
	},
}

func waitForTest(started domain.StartedTest, timeout time.Duration) (domain.TestResult, error) {
	killed := make(chan error, 1)
	timer := time.AfterFunc(timeout, func() {
		killed <- started.Cmd().Process.Kill()
	})

	// Always reap the process and finish copying its output. If it exited
	// before Kill ran, preserve the real test result.
	result, err := bench.WaitTest(started)
	if !timer.Stop() && <-killed == nil {
		result.Output = started.Stdout().String()
		result.ErrorOutput = started.Stderr().String()
		return result, fmt.Errorf("test timed out after %s", timeout)
	}
	return result, err
}

func runTest(test domain.Test, testName string) error {
	started, err := bench.StartTest(test)
	handle(err)

	if test.Input != "" {
		fmt.Println("------------- INPUT -------------")
		fmt.Println(test.Input)
	}

	r, err := waitForTest(started, time.Duration(timeoutSeconds)*time.Second)

	if r.Output != "" {
		fmt.Println("------------- OUTPUT ------------")
		fmt.Println(r.Output)
	}
	if r.ErrorOutput != "" {
		fmt.Println("------------- ERROR -------------")
		fmt.Println(r.ErrorOutput)
	}

	var template string
	if testName != "" {
		template = "Test " + testName + " - %s: %s\n"
	} else {
		template = "Test - %s: %s\n"
	}

	if err != nil {
		fmt.Println("-------- EXPECTED OUTPUT --------")
		fmt.Println(test.ExpectedOutput)

		const spaces = "  "
		fmt.Fprintf(os.Stderr, template, "FAIL",
			strings.ReplaceAll(err.Error(), "\n", "\n"+spaces),
		)
		os.Exit(2)
	}
	fmt.Printf(template, "PASS", testName)

	if test.Input != "" || r.Output != "" || r.ErrorOutput != "" {
		fmt.Println("-------------- END --------------")
	}
	return nil
}

func init() {
	rootCmd.AddCommand(testCmd)
	testCmd.PersistentFlags().Int32Var(&timeoutSeconds, "timeout", 10, "Time limit for each test in seconds (excluding build time)")
	testCmd.Flags().StringP("input", "i", "", "Test input")
	testCmd.Flags().StringP("output", "o", "", "Expected test output")
	testCmd.Flags().StringP("name", "n", "", "Test name")

	testCmd.MarkFlagRequired("input")
	testCmd.MarkFlagRequired("output")
}
