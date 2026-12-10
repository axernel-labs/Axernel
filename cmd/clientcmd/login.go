package clientcmd

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	sdk "github.com/Stackdome/Axernel-Strands/sdk/go"
	"github.com/spf13/cobra"
)

func NewLoginCommand() *cobra.Command {
	var serverURL string
	var noBrowser bool
	command := &cobra.Command{
		Use:   "login",
		Short: "Sign in to Axernel from the browser",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return login(cmd, serverURL, noBrowser)
		},
	}
	command.Flags().StringVar(&serverURL, "server", "", "Axernel server URL (defaults to AXERNEL_URL)")
	command.Flags().BoolVar(&noBrowser, "no-browser", false, "Print the approval URL without opening a browser")
	return command
}

func login(cmd *cobra.Command, serverURL string, noBrowser bool) error {
	if strings.TrimSpace(serverURL) == "" {
		serverURL = os.Getenv("AXERNEL_URL")
	}
	if strings.TrimSpace(serverURL) == "" {
		return errors.New("set --server or AXERNEL_URL to the Axernel server URL")
	}
	server, err := parseServerURL(serverURL)
	if err != nil {
		return err
	}
	client := sdk.NewClient(sdk.ClientSpec{
		BaseURL: server.String(),
		HTTPClient: &http.Client{
			Timeout: apiRequestTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	})
	authentication := client.API.AuthenticationApi
	started, _, err := authentication.StartCLILogin(cmd.Context()).Execute()
	if err != nil {
		return apiError("start CLI sign-in", err)
	}
	if started == nil || started.UserCode == "" || started.DeviceCode == "" || started.ExpiresIn <= 0 || started.PollInterval <= 0 {
		return errors.New("the server returned an incomplete CLI sign-in")
	}

	ctx, cancel := context.WithTimeout(cmd.Context(), time.Duration(started.ExpiresIn)*time.Second)
	defer cancel()
	link, err := approvalURL(server, started.VerificationPath)
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	if _, err := fmt.Fprintf(out, "Open %s\nEnter code %s to approve this sign-in.\n", link, started.UserCode); err != nil {
		return err
	}
	if !noBrowser {
		openLoginBrowser(ctx, link)
	}
	created, err := collectLogin(ctx, authentication, started)
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return errors.New("CLI sign-in expired. Run axernel login again.")
		}
		return err
	}
	if err := saveCredentials(credentials{Server: server.String(), Token: created.Secret}); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Signed in to %s until %s.\n", server, created.Token.GetExpiresAt().Local().Format(time.DateOnly))
	return err
}

func collectLogin(ctx context.Context, authentication *api.AuthenticationApiService, started *api.CLILoginStartResponse) (*api.CreatedAPIToken, error) {
	pollInterval := time.Duration(started.PollInterval) * time.Second
	delay := pollInterval
	request := authentication.CollectCLILogin(ctx).CollectCLILoginRequest(api.CollectCLILoginRequest{DeviceCode: started.DeviceCode})
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}
		created, response, err := request.Execute()
		switch {
		case response != nil && response.StatusCode == http.StatusNotFound:
			return nil, errors.New("CLI sign-in is no longer available. Run axernel login again.")
		case err != nil:
			return nil, apiError("collect CLI sign-in", err)
		case response != nil && response.StatusCode == http.StatusAccepted:
			delay = pollInterval
		case response != nil && response.StatusCode == http.StatusOK && created != nil && created.Secret != "":
			return created, nil
		default:
			return nil, errors.New("the server returned an unexpected CLI sign-in response")
		}
	}
}
