package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func randomHex(n int) (string, error) {
	b := make([]byte, n) 
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	hexStr := hex.EncodeToString(b)
	return hexStr[:n], nil 
}

func handlePythonExecution(
	ctx context.Context,
	request mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	argsMap, ok := request.Params.Arguments.(map[string]any)

	code, ok := argsMap["code"].(string)
	if !ok {
		return mcp.NewToolResultError("Missing code argument"), nil
	}

	foldername, err := randomHex(9)
	
	if err != nil {
		return mcp.NewToolResultError(
			fmt.Sprintf("Failed to create random folder name: %v", err),
		), nil
	}
	tmpDir, err := os.MkdirTemp("", string(foldername))
	log.Printf("Using temp dir: %s", tmpDir)
	defer os.RemoveAll(tmpDir)

	err = os.WriteFile(path.Join(tmpDir, "script.py"), []byte(code), 0644)
	if err != nil {
		return mcp.NewToolResultError(
			fmt.Sprintf("Failed to write script to file: %v", err),
		), nil
	}

	cmdArgs := []string{
		"run",
		"--rm",
		"-v",
		fmt.Sprintf("%s:/app", tmpDir),
		"--network", "none",
		"--memory", "50m",
		"--cpus", "0.5",
		"python:3.12-alpine",
	}




	cmdArgs = append(cmdArgs, "python", "/app/script.py")

	cmd := exec.Command("docker", cmdArgs...)
	out, err := cmd.Output()
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			return mcp.NewToolResultError(
				fmt.Sprintf(
					"Python exited with code %d: %s",
					exitError.ExitCode(),
					string(exitError.Stderr),
				),
			), nil
		}
		return mcp.NewToolResultError(
			fmt.Sprintf("Execution failed: %v", err),
		), nil
	}

	return mcp.NewToolResultText(string(out)), nil
}


func main() {
	mcpServer := server.NewMCPServer(
		"secure-python-mcp-server",
		"1.0.0",
	)

	pythonTool := mcp.NewTool(
		"execute-python",
		mcp.WithDescription(
			"Execute Python code in an isolated environment",
		),
		mcp.WithString(
			"code",
			mcp.Description("The Python code to execute"),
			mcp.Required(),
		),
	)

	mcpServer.AddTool(pythonTool, handlePythonExecution)


	if err := server.ServeStdio(mcpServer); err != nil {
		log.Fatalf("Server error: %v", err)
	}


	
}