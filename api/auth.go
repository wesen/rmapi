package api

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/google/uuid"
	"github.com/juruen/rmapi/config"
	"github.com/juruen/rmapi/log"
	"github.com/juruen/rmapi/model"
	"github.com/juruen/rmapi/transport"
)

const (
	defaultDeviceDesc string = "desktop-linux"
)

func AuthHttpCtx(reAuth, nonInteractive bool) (*transport.HttpClientCtx, error) {
	configPath, err := config.ConfigPath()
	if err != nil {
		return nil, fmt.Errorf("failed to get config path: %w", err)
	}
	authTokens := config.LoadTokens(configPath)
	httpClientCtx := transport.CreateHttpClientCtx(authTokens)

	if authTokens.DeviceToken == "" {
		if nonInteractive {
			return nil, fmt.Errorf("missing device token and non-interactive mode enabled; run `rmapi account` to register a device token")
		}
		deviceToken, err := newDeviceToken(&httpClientCtx, readCode())

		if err != nil {
			return nil, fmt.Errorf("failed to create device token from one-time code: %w", err)
		}

		log.Trace.Println("device token", deviceToken)

		authTokens.DeviceToken = deviceToken
		httpClientCtx.Tokens.DeviceToken = deviceToken

		config.SaveTokens(configPath, authTokens)
	}

	if authTokens.UserToken == "" || reAuth {
		userToken, err := newUserToken(&httpClientCtx)

		if err == transport.ErrUnauthorized {
			log.Trace.Println("Invalid deviceToken, resetting")
			authTokens.DeviceToken = ""
			httpClientCtx.Tokens.DeviceToken = ""
			authTokens.UserToken = ""
			httpClientCtx.Tokens.UserToken = ""
			config.SaveTokens(configPath, authTokens)

			if nonInteractive {
				return nil, fmt.Errorf("device token rejected (401); run `rmapi reset` then `rmapi account` to re-register")
			}

			// Interactive recovery: prompt for a new one-time code to obtain a fresh device token,
			// then retry fetching a user token once.
			deviceToken, err2 := newDeviceToken(&httpClientCtx, readCode())
			if err2 != nil {
				return nil, fmt.Errorf("failed to create device token from one-time code after 401: %w", err2)
			}
			authTokens.DeviceToken = deviceToken
			httpClientCtx.Tokens.DeviceToken = deviceToken
			config.SaveTokens(configPath, authTokens)

			userToken, err = newUserToken(&httpClientCtx)
			if err != nil {
				return nil, fmt.Errorf("failed to create user token after re-registering device: %w", err)
			}
		} else if err != nil {
			return nil, fmt.Errorf("failed to create user token from device token: %w", err)
		}

		log.Trace.Println("user token:", userToken)

		authTokens.UserToken = userToken
		httpClientCtx.Tokens.UserToken = userToken

		config.SaveTokens(configPath, authTokens)
	}

	return &httpClientCtx, nil
}

func readCode() string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter one-time code (go to https://my.remarkable.com/device/browser/connect): ")
	code, _ := reader.ReadString('\n')

	code = strings.TrimSuffix(code, "\n")
	code = strings.TrimSuffix(code, "\r")

	if len(code) != 8 {
		log.Error.Println("Code has the wrong length, it should be 8")
		return readCode()
	}

	return code
}

func newDeviceToken(http *transport.HttpClientCtx, code string) (string, error) {
	uuid := uuid.New()

	req := model.DeviceTokenRequest{code, defaultDeviceDesc, uuid.String()}

	resp := transport.BodyString{}
	err := http.Post(transport.EmptyBearer, config.NewTokenDevice, req, &resp)

	if err != nil {
		return "", err
	}

	return resp.Content, nil
}

func newUserToken(http *transport.HttpClientCtx) (string, error) {
	resp := transport.BodyString{}
	err := http.Post(transport.DeviceBearer, config.NewUserDevice, nil, &resp)

	if err != nil {
		return "", err
	}

	return resp.Content, nil
}
