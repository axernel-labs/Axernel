package clientcmd

import (
	"context"
	"errors"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

func approvalURL(server *url.URL, verificationPath string) (string, error) {
	path, err := url.Parse(verificationPath)
	if err != nil || !strings.HasPrefix(verificationPath, "/") ||
		path.Host != "" || strings.ContainsAny(path.Path, "\\\r\n\t") {
		return "", errors.New("the server returned an invalid CLI approval path")
	}
	return server.ResolveReference(path).String(), nil
}

func openLoginBrowser(ctx context.Context, link string) {
	var args []string
	switch runtime.GOOS {
	case "darwin":
		args = []string{"open", link}
	case "linux":
		args = []string{"xdg-open", link}
	case "windows":
		args = []string{"rundll32", "url.dll,FileProtocolHandler", link}
	default:
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	// The printed URL also works when a local browser is unavailable.
	_ = exec.CommandContext(ctx, args[0], args[1:]...).Run()
}
