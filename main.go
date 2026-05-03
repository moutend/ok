package main

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

//go:embed wavs/good.wav
var goodWAV []byte

//go:embed wavs/bad.wav
var badWAV []byte

type soundAsset struct {
	name string
	data []byte
}

func main() {
	status := parseStatus(os.Args[1:])
	sound := soundForStatus(status)

	if err := playSound(sound); err != nil {
		fmt.Fprintf(os.Stderr, "ok: %v\n", err)
		os.Exit(1)
	}
}

func parseStatus(args []string) int {
	if len(args) == 0 {
		return 0
	}

	status, err := strconv.Atoi(args[0])
	if err != nil {
		return 127
	}

	return status
}

func soundForStatus(status int) soundAsset {
	if status == 0 {
		return soundAsset{name: "good.wav", data: goodWAV}
	}

	return soundAsset{name: "bad.wav", data: badWAV}
}

func playSound(sound soundAsset) error {
	file, err := os.CreateTemp("", "ok-*.wav")
	if err != nil {
		return fmt.Errorf("create temporary sound file: %w", err)
	}
	path := file.Name()
	defer os.Remove(path)

	if _, err := file.Write(sound.data); err != nil {
		file.Close()
		return fmt.Errorf("write %s: %w", sound.name, err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close %s: %w", sound.name, err)
	}

	cmd, err := soundCommand(runtime.GOOS, path)
	if err != nil {
		return err
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("play %s: %w", sound.name, err)
	}

	return nil
}

func soundCommand(goos, path string) (*exec.Cmd, error) {
	switch goos {
	case "darwin":
		return exec.Command("afplay", path), nil
	case "windows":
		escapedPath := strings.ReplaceAll(path, "'", "''")
		script := fmt.Sprintf("(New-Object Media.SoundPlayer '%s').PlaySync()", escapedPath)
		return exec.Command("powershell", "-c", script), nil
	case "linux":
		return exec.Command("aplay", path), nil
	default:
		return nil, errors.New("unsupported platform: " + goos)
	}
}
