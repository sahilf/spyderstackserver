package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"golang.org/x/oauth2"
	"io"
	"net/http"
	"net/http/httptest"
	"spyderstack-backend/internal/api"
	"spyderstack-backend/internal/constants"
	"spyderstack-backend/internal/handler"
	"spyderstack-backend/pkg/mongodb"
	"testing"
	"time"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	testMongoURI   = "mongodb://localhost:27017"
	testDatabase   = "test_db"
	testCollection = "user"
	testTimeout    = 10 * time.Second
	sessionSecret  = "test-session"
)

func pointer[T any](v T) *T {
	return &v
}

// roundTripperFunc is a helper to mock http.Client
type roundTripperFunc func(req *http.Request) *http.Response

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req), nil
}

type MockOAuthClient struct {
	ExchangeFunc func(ctx context.Context, code string) (*oauth2.Token, error)
	ClientFunc   func(ctx context.Context, token *oauth2.Token) *http.Client
}

func (m *MockOAuthClient) Exchange(ctx context.Context, code string) (*oauth2.Token, error) {
	return m.ExchangeFunc(ctx, code)
}

func (m *MockOAuthClient) Client(ctx context.Context, token *oauth2.Token) *http.Client {
	return m.ClientFunc(ctx, token)
}

func clearDatabaseAndCollection(t *testing.T, dbName string, collectionName string) {
	client, err := mongo.NewClient(options.Client().ApplyURI(testMongoURI))
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()
	require.NoError(t, client.Connect(ctx))
	defer client.Disconnect(ctx)

	db := client.Database(dbName)
	_ = db.Collection(collectionName).Drop(ctx)
}

func setupTestMongo(t *testing.T) mongodb.DbClient {
	clearDatabaseAndCollection(t, testDatabase, testCollection)

	client, err := mongodb.NewMongoDBClient(testMongoURI, testDatabase, testTimeout)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = client.DropCollection(testCollection, nil)
		_ = client.Close()
	})
	return client
}

func TestHandleGoogleCallback_Success(t *testing.T) {
	e := echo.New()

	mockOAuth := MockOAuthClient{
		ExchangeFunc: func(ctx context.Context, code string) (*oauth2.Token, error) {
			return &oauth2.Token{AccessToken: "dummy-token"}, nil
		},
		ClientFunc: func(ctx context.Context, token *oauth2.Token) *http.Client {
			return &http.Client{
				Transport: roundTripperFunc(func(req *http.Request) *http.Response {
					assert.Equal(t, handler.USER_INFO_URL, req.URL.String())
					user := api.User{
						Email: "test@example.com",
						Name:  "Test User",
					}
					body, _ := json.Marshal(user)
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(bytes.NewReader(body)),
						Header:     make(http.Header),
					}
				}),
			}
		},
	}

	store := sessions.NewCookieStore([]byte(sessionSecret))
	mongoClient := setupTestMongo(t)

	h := &handler.APIHandler{
		OAuthClient:    &mockOAuth,
		SessionStore:   store,
		MongoDBClient:  mongoClient,
		UserCollection: testCollection,
	}

	req := httptest.NewRequest(http.MethodGet, "/auth/google/callback?code=test-code", nil)
	rec := httptest.NewRecorder()
	ctx := e.NewContext(req, rec)

	err := h.HandleGoogleCallback(ctx, api.HandleGoogleCallbackParams{Code: "test-code"})
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)

	var user api.User
	json.NewDecoder(rec.Body).Decode(&user)
	assert.Equal(t, "test@example.com", user.Email)
	assert.Equal(t, "Test User", user.Name)
}

func TestLogoutUser(t *testing.T) {
	e := echo.New()
	store := sessions.NewCookieStore([]byte(sessionSecret))

	h := &handler.APIHandler{
		SessionStore: store,
	}

	req := httptest.NewRequest(http.MethodGet, "/logout", nil)
	rec := httptest.NewRecorder()
	ctx := e.NewContext(req, rec)

	// Create session manually
	session, _ := store.Get(req, handler.SESSION_NAME)
	session.Values[constants.SessionKeyEmail] = "test@example.com"
	session.Save(req, rec)

	// Use updated request with session cookie
	req.Header.Set("Cookie", rec.Header().Get("Set-Cookie"))
	rec = httptest.NewRecorder()
	ctx = e.NewContext(req, rec)

	err := h.LogoutUser(ctx)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp api.LogoutResponse
	json.NewDecoder(rec.Body).Decode(&resp)
	assert.Equal(t, "Logout successful", *resp.Message)
}

func TestGetSessionStatus(t *testing.T) {
	e := echo.New()
	store := sessions.NewCookieStore([]byte(sessionSecret))

	h := &handler.APIHandler{
		SessionStore: store,
	}

	// --- Case 1: User is logged in ---
	req := httptest.NewRequest(http.MethodGet, "/session-status", nil)
	rec := httptest.NewRecorder()
	ctx := e.NewContext(req, rec)

	// Create session with user info
	session, _ := store.Get(req, handler.SESSION_NAME)
	session.Values[constants.SessionKeyUserName] = "Test User"
	session.Values[constants.SessionKeyEmail] = "test@example.com"
	session.Save(req, rec)

	// Use updated request with session cookie
	req.Header.Set("Cookie", rec.Header().Get("Set-Cookie"))
	rec = httptest.NewRecorder()
	ctx = e.NewContext(req, rec)

	err := h.GetSessionStatus(ctx)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)

	var user api.User
	json.NewDecoder(rec.Body).Decode(&user)
	assert.Equal(t, "Test User", user.Name)
	assert.Equal(t, "test@example.com", user.Email)

	// --- Case 2: User is not logged in ---
	req2 := httptest.NewRequest(http.MethodGet, "/session-status", nil)
	rec2 := httptest.NewRecorder()
	ctx2 := e.NewContext(req2, rec2)

	err = h.GetSessionStatus(ctx2)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, rec2.Code)

	var resp api.ErrorResponse
	json.NewDecoder(rec2.Body).Decode(&resp)
	assert.NotNil(t, resp.Error)
}
