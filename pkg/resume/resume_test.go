package resume

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// The token and the first report are the specification's own example.
const specToken = "dummy-token-replace-me"

func TestSeal(t *testing.T) {
	assert.Equal(t,
		"\x1b]7577;pid=90412:time=1795543200:argv=cmVzdW1lLXdyYXA=,c3No,ZGV2Ym94"+
			":mac=e76149d0ba54a83570ffab0583867dacdfa23928ba9d18604f0badea88b62b65\x1b\\",
		seal("pid=90412:time=1795543200:argv=cmVzdW1lLXdyYXA=,c3No,ZGV2Ym94", specToken),
	)
}

func TestInit(t *testing.T) {
	scenarios := []struct {
		name          string
		args          []string
		expectedToken string
	}{
		{name: "started without arguments", args: []string{"lazygit"}, expectedToken: specToken},
		{name: "started with arguments", args: []string{"lazygit", "--path", "/repo"}, expectedToken: ""},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			withProcessState(t, s.args, "")
			t.Setenv(tokenEnvVar, specToken)

			Init()

			assert.Equal(t, s.expectedToken, token)
			_, inEnvironment := os.LookupEnv(tokenEnvVar)
			assert.False(t, inEnvironment)
		})
	}
}

func TestReport(t *testing.T) {
	withProcessState(t, os.Args, specToken)

	body := openSequence(t, Report("/path/to/repo"))

	assert.Equal(t,
		"argv="+base64.StdEncoding.EncodeToString([]byte("lazygit"))+
			":cwd="+base64.StdEncoding.EncodeToString([]byte("/path/to/repo")),
		body,
	)
}

func TestClear(t *testing.T) {
	withProcessState(t, os.Args, specToken)

	assert.Equal(t, "clear=1", openSequence(t, Clear()))
}

func TestNothingToReportWithoutToken(t *testing.T) {
	withProcessState(t, os.Args, "")

	assert.Empty(t, Report("/path/to/repo"))
	assert.Empty(t, Clear())
}

// Sets what Init reads and writes, and puts it back when the test ends.
func withProcessState(t *testing.T, args []string, tokenValue string) {
	t.Helper()

	originalArgs, originalToken := os.Args, token
	t.Cleanup(func() { os.Args, token = originalArgs, originalToken })

	os.Args, token = args, tokenValue
}

// Checks everything a sequence carries for the terminal's sake (this process,
// the current time, the hash) and returns the keys that say what to do.
func openSequence(t *testing.T, sequence string) string {
	t.Helper()

	matches := regexp.MustCompile(`^\x1b\]7577;((pid=(\d+):time=(\d+)):(.+)):mac=([0-9a-f]{64})\x1b\\$`).
		FindStringSubmatch(sequence)
	if !assert.NotNil(t, matches, "malformed sequence: %q", sequence) {
		t.FailNow()
	}

	assert.Equal(t, strconv.Itoa(os.Getpid()), matches[3])

	reportedAt, err := strconv.ParseInt(matches[4], 10, 64)
	assert.NoError(t, err)
	assert.InDelta(t, time.Now().Unix(), reportedAt, 5)

	assert.Equal(t, fmt.Sprintf("%x", sha256.Sum256([]byte(matches[1]+":"+specToken))), matches[6])

	return matches[5]
}
