package build

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
)

type UA struct {
	Product string
	Version string
	Service string
	Env     string
	Inst    string
	Commit  string
}

func BuildUserAgent(u UA) string {
	plat := fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH)
	gover := runtime.Version()
	parts := []string{
		fmt.Sprintf("%s/%s", clean(u.Product), clean(u.Version)),
		fmt.Sprintf("(%s; %s)", plat, gover),
		fmt.Sprintf("service=%s", clean(u.Service)),
		fmt.Sprintf("env=%s", clean(u.Env)),
		fmt.Sprintf("inst=%s", clean(u.Inst)),
	}
	if u.Commit != "" {
		parts = append(parts, fmt.Sprintf("commit=%s", short(u.Commit)))
	}
	ua := strings.Join(parts, " ")
	if len(ua) > 240 {
		ua = ua[:240] // hard limit
	}
	return ua
}

func clean(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, " ", "-")
	s = strings.ReplaceAll(s, ";", "-")
	return s
}
func short(s string) string {
	if len(s) > 12 {
		return s[:12]
	}
	return s
}

func DefaultUA() string {
	commit := os.Getenv("GIT_SHA")
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, s := range bi.Settings {
			if s.Key == "vcs.revision" && commit == "" {
				commit = s.Value
			}
		}
	}
	host, _ := os.Hostname()
	return BuildUserAgent(UA{
		Product: "Go-Scheduler",
		Version: os.Getenv("APP_VERSION"),
		Service: "go-scheduler",
		Env:     os.Getenv("APP_ENV"),
		Inst:    host,
		Commit:  commit,
	})
}
