package cmd

import (
	"io"
	"os"
	"testing"
	"time"

	"github.com/mniak/bench/domain"
	"github.com/mniak/bench/impl"
	"github.com/stretchr/testify/require"
)

// Run the test binary as a submission without relying on shell utilities.
func TestMain(m *testing.M) {
	switch os.Getenv("BENCH_TEST_HELPER") {
	case "sleep":
		time.Sleep(5 * time.Second)
		os.Exit(0)
	case "echo":
		_, err := io.Copy(os.Stdout, os.Stdin)
		if err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func startHelper(t *testing.T, mode, expected string) domain.StartedTest {
	t.Helper()
	program, err := os.Executable()
	require.NoError(t, err)
	require.NoError(t, os.Setenv("BENCH_TEST_HELPER", mode))
	defer os.Unsetenv("BENCH_TEST_HELPER")
	started, err := impl.NewTester().Start(domain.Test{
		Program: program, Input: "hello", ExpectedOutput: expected,
	})
	require.NoError(t, err)
	return started
}

func TestWaitForTestTimeout(t *testing.T) {
	started := startHelper(t, "sleep", "")
	_, err := waitForTest(started, 100*time.Millisecond)
	require.EqualError(t, err, "test timed out after 100ms")
	require.NotNil(t, started.Cmd().ProcessState)
}

func TestWaitForTestBeforeDeadline(t *testing.T) {
	for _, expected := range []string{"hello", "different"} {
		t.Run(expected, func(t *testing.T) {
			started := startHelper(t, "echo", expected)
			result, err := waitForTest(started, 5*time.Second)
			require.Equal(t, "hello", result.Output)
			if expected == "hello" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, "output expectation not satisfied")
			}
		})
	}
}
