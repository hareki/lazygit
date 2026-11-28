// Package resume tells the terminal how to start lazygit again after the
// terminal itself restarts, through the Program Resume Protocol (OSC 7577):
// https://www.superlogical.com/rex/docs/build/program-resume
package resume

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
	"time"
)

const tokenEnvVar = "OSC7577_TOKEN"

// The terminal's proof that a report comes from a program it started. Empty
// when this lazygit has nothing to report.
var token string

// Init takes the token out of the environment, so that no program lazygit
// starts can report in its place. The token is only kept by a lazygit started
// without arguments: the resumed lazygit gets none, and finds its repo from
// the directory it starts in.
func Init() {
	value := os.Getenv(tokenEnvVar)
	_ = os.Unsetenv(tokenEnvVar)

	if len(os.Args) == 1 {
		token = value
	}
}

// Report returns the sequence that has the terminal start lazygit again in
// dir. It is empty when there is nothing to report.
func Report(dir string) string {
	encode := base64.StdEncoding.EncodeToString

	return sequence("argv=" + encode([]byte("lazygit")) + ":cwd=" + encode([]byte(dir)))
}

// Clear returns the sequence that takes back the last report. It is empty when
// there is nothing to report.
func Clear() string {
	return sequence("clear=1")
}

func sequence(keys string) string {
	if token == "" {
		return ""
	}

	return seal(fmt.Sprintf("pid=%d:time=%d:%s", os.Getpid(), time.Now().Unix(), keys), token)
}

// seal ends a report's body with the hash that shows the sender knows the
// token, which is how the token itself stays out of the terminal's input.
func seal(body string, token string) string {
	mac := sha256.Sum256([]byte(body + ":" + token))

	return fmt.Sprintf("\x1b]7577;%s:mac=%x\x1b\\", body, mac)
}
