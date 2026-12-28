package platform

import (
	"os/exec"
	"runtime"
)

// OpenURL shows a web address in the player's browser.
func OpenURL(url string) error {
	command := exec.Command("xdg-open", url)
	if runtime.GOOS == "windows" {
		command = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	}
	if err := command.Start(); err != nil {
		return err
	}
	go command.Wait()
	return nil
}
