package unit

import (
	"strings"
	"testing"
	"time"

	"github.com/rbean/nagflow/src/lib"
)

func TestRunCommand_Success(t *testing.T) {
	// Execute
	result := lib.RunCommand("echo", []string{"hello world"}, 5*time.Second)

	// Assert
	if result.Error != nil {
		t.Errorf("Expected no error, got: %v", result.Error)
	}
	if result.ExitCode != 0 {
		t.Errorf("Expected exit code 0, got: %d", result.ExitCode)
	}
	if !strings.Contains(result.Stdout, "hello world") {
		t.Errorf("Expected stdout to contain 'hello world', got: %s", result.Stdout)
	}
}

func TestRunCommand_NonZeroExit(t *testing.T) {
	// Execute - /bin/false always exits with 1
	result := lib.RunCommand("/bin/false", []string{}, 5*time.Second)

	// Assert
	if result.Error == nil {
		t.Error("Expected error for failed command")
	}
	if result.ExitCode == 0 {
		t.Errorf("Expected non-zero exit code, got: %d", result.ExitCode)
	}
}

func TestRunCommand_CommandNotFound(t *testing.T) {
	// Execute
	result := lib.RunCommand("/nonexistent/command", []string{}, 5*time.Second)

	// Assert
	if result.Error == nil {
		t.Error("Expected error for non-existent command")
	}
	if result.ExitCode == 0 {
		t.Error("Expected non-zero exit code for non-existent command")
	}
}

func TestRunCommand_Timeout(t *testing.T) {
	// Execute - sleep for longer than timeout
	result := lib.RunCommand("sleep", []string{"10"}, 100*time.Millisecond)

	// Assert
	if result.Error == nil {
		t.Error("Expected error for timeout")
	}
}

func TestRunCommand_StderrCapture(t *testing.T) {
	// Execute - redirect stdout to stderr
	result := lib.RunCommand("bash", []string{"-c", "echo error message >&2"}, 5*time.Second)

	// Assert
	if !strings.Contains(result.Stderr, "error message") {
		t.Errorf("Expected stderr to contain 'error message', got: %s", result.Stderr)
	}
}

func TestRunCommandWithStdin_Success(t *testing.T) {
	// Execute - pipe input to command
	result := lib.RunCommandWithStdin("cat", []string{}, "test input", 5*time.Second)

	// Assert
	if result.Error != nil {
		t.Errorf("Expected no error, got: %v", result.Error)
	}
	if !strings.Contains(result.Stdout, "test input") {
		t.Errorf("Expected stdout to contain 'test input', got: %s", result.Stdout)
	}
}

func TestRunCommandWithStdin_MultilineInput(t *testing.T) {
	// Execute
	input := "line1\nline2\nline3"
	result := lib.RunCommandWithStdin("cat", []string{}, input, 5*time.Second)

	// Assert
	if result.Error != nil {
		t.Errorf("Expected no error, got: %v", result.Error)
	}
	if !strings.Contains(result.Stdout, "line1") || !strings.Contains(result.Stdout, "line2") {
		t.Errorf("Expected stdout to contain multiline input, got: %s", result.Stdout)
	}
}

func TestCheckCommandExists_ValidCommand(t *testing.T) {
	// Execute - 'echo' should always exist
	exists := lib.CheckCommandExists("echo")

	// Assert
	if !exists {
		t.Error("Expected 'echo' command to exist")
	}
}

func TestCheckCommandExists_InvalidCommand(t *testing.T) {
	// Execute
	exists := lib.CheckCommandExists("nonexistent-command-12345")

	// Assert
	if exists {
		t.Error("Expected non-existent command to return false")
	}
}

func TestCheckCommandExists_GitHubCLI(t *testing.T) {
	// Execute
	exists := lib.CheckCommandExists("gh")

	// Assert
	// This might pass or fail depending on environment
	// Just log the result for now
	t.Logf("GitHub CLI (gh) exists: %v", exists)
}

func TestCheckCommandExists_ClaudeCLI(t *testing.T) {
	// Execute
	exists := lib.CheckCommandExists("claude")

	// Assert
	// This might pass or fail depending on environment
	t.Logf("Claude CLI exists: %v", exists)
}
