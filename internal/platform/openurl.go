package platform

import (
	"os/exec"
	"runtime"
)

// OpenURL shows a web address in the player's browser.
func OpenURL(url string) error {
	command := exec.Command("xdg-open", url)
	switch runtime.GOOS {
	case "windows":
		command = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		command = exec.Command("open", url)
	}
	if err := command.Start(); err != nil {
		return err
	}
	go command.Wait()
	return nil
}
