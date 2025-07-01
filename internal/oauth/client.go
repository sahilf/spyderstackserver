package oauth

import (
	"context"
	"golang.org/x/oauth2"
	"net/http"
)

type OAuthClient interface {
	Exchange(ctx context.Context, code string) (*oauth2.Token, error)
	Client(ctx context.Context, token *oauth2.Token) *http.Client
}
