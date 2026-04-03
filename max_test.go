package max

import (
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/joho/godotenv"
)

func TestMain(m *testing.M) {
	_ = godotenv.Load(".env")
	os.Exit(m.Run())
}

func getIntEnv(t *testing.T, env string) *int {
	val := os.Getenv(env)
	if val != "" {
		valInt, err := strconv.Atoi(val)
		if err != nil {
			t.Fatalf("getIntEnv() for %s strconv.Atoi(): %v", env, err)
		}
		return &valInt
	}

	return nil
}

func TestSendTextToUser(t *testing.T) {
	botToken := os.Getenv("BOT_TOKEN")
	userIDStr := os.Getenv("USER_ID")

	var httpTransp *HTTPTransportConfig
	tlsHandshakeTimeout := getIntEnv(t, "TLS_HANDSHAKE_TIMEOUT")
	if tlsHandshakeTimeout != nil {
		httpTransp = &HTTPTransportConfig{
			TLSHandshakeTimeout: time.Duration(*tlsHandshakeTimeout) * time.Second,
		}
	}

	if botToken == "" {
		t.Fatal("BOT_TOKEN is not set")
	}
	if userIDStr == "" {
		t.Fatal("USER_ID is not set")
	}

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		t.Fatalf("strconv.ParseInt(USER_ID): %v", err)
	}

	body, err := SendText(
		botToken,
		SendTextParams{
			UserID: userID,
			Text:   "test message to user from go test",
		},
		httpTransp,
	)
	if err != nil {
		t.Fatalf("SendText() error = %v", err)
	}

	if len(body) == 0 {
		t.Fatal("expected non-empty response body")
	}
}
