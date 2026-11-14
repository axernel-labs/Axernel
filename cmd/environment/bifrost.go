package environment

import (
	"net/http"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/gateway/bifrost"
)

const bifrostAdminRequestTimeout = 30 * time.Second

func (e *environmentImpl) initializeBifrost() {
	settings := e.Config.Bifrost

	e.BifrostClient = bifrost.NewClient(bifrost.ClientSpec{
		AdminURL:      settings.AdminURL,
		AdminUsername: settings.AdminUsername,
		AdminPassword: settings.AdminPassword,
		HTTPClient: &http.Client{
			Timeout: bifrostAdminRequestTimeout,
		},
	})
}
