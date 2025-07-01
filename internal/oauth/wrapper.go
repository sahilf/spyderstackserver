package oauth

import (
	"context"
	"golang.org/x/oauth2"
	"net/http"
)

type GoogleOAuthWrapper struct {
	Config *oauth2.Config
}

func (g *GoogleOAuthWrapper) Exchange(ctx context.Context, code string) (*oauth2.Token, error) {
	return g.Config.Exchange(ctx, code)
}

func (g *GoogleOAuthWrapper) Client(ctx context.Context, token *oauth2.Token) *http.Client {
	return g.Config.Client(ctx, token)
}
