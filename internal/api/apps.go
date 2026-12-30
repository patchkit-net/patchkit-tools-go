package api

import (
	"context"
	"fmt"

	"github.com/patchkit-net/patchkit-tools-go/internal/redact"
)

// GetApp retrieves application details by secret.
func (c *Client) GetApp(ctx context.Context, secret string) (*App, error) {
	redact.Register(secret)
	var app App
	if err := c.Get(ctx, fmt.Sprintf("1/apps/%s", secret), &app); err != nil {
		return nil, err
	}
	app.registerSecrets()
	return &app, nil
}

// ListApps lists all applications accessible to the API key.
func (c *Client) ListApps(ctx context.Context) ([]App, error) {
	var apps []App
	if err := c.Get(ctx, "1/apps", &apps); err != nil {
		return nil, err
	}
	for i := range apps {
		apps[i].registerSecrets()
	}
	return apps, nil
}

// registerSecrets keeps the secrets of the app out of all messages.
func (a *App) registerSecrets() {
	redact.Register(a.Secret)
	if a.ParentGroup != nil {
		redact.Register(a.ParentGroup.Secret)
	}
}
