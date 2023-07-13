package main

import (
	"flag"
	"fmt"
	"os"
	"summarize-feedly/feedly"
	"testing"
)

func TestCheckEnvironmentVariables(t *testing.T) {
	flag.Parse()
	tests := []struct {
		name               string
		feedlyRefreshToken string
		dbHost             string
		dbUser             string
		dbPassword         string
		streamId           string
		expectedError      error
		expectedConfig     feedly.DBConfig
	}{
		{
			name:               "valid environment variables",
			feedlyRefreshToken: "test_token",
			dbHost:             "test_host",
			dbUser:             "test_user",
			dbPassword:         "test_password",
			streamId:           "user/111111-2222222-33333333/category/testtest",
			expectedError:      nil,
			expectedConfig:     feedly.DBConfig{Host: "test_host", User: "test_user", Password: "test_password"},
		},
		{
			name:               "missing FEEDLY_REFRESH_TOKEN",
			feedlyRefreshToken: "",
			dbHost:             "test_host",
			dbUser:             "test_user",
			dbPassword:         "test_password",
			streamId:           "user/111111-2222222-33333333/category/testtest",
			expectedError:      fmt.Errorf("FEEDLY_REFRESH_TOKEN is not set"),
			expectedConfig:     feedly.DBConfig{Host: "test_host", User: "test_user", Password: "test_password"},
		},
		{
			name:               "missing DB_HOST",
			feedlyRefreshToken: "test_token",
			dbHost:             "",
			dbUser:             "test_user",
			dbPassword:         "test_password",
			streamId:           "user/111111-2222222-33333333/category/testtest",
			expectedError:      fmt.Errorf("DB_HOST is not set"),
			expectedConfig:     feedly.DBConfig{Host: "", User: "test_user", Password: "test_password"},
		},
		{
			name:               "missing DB_USER",
			feedlyRefreshToken: "test_token",
			dbHost:             "test_host",
			dbUser:             "",
			dbPassword:         "test_password",
			streamId:           "user/111111-2222222-33333333/category/testtest",
			expectedError:      fmt.Errorf("DB_USER is not set"),
			expectedConfig:     feedly.DBConfig{Host: "test_host", User: "", Password: "test_password"},
		},
		{
			name:               "missing DB_PASSWORD",
			feedlyRefreshToken: "test_token",
			dbHost:             "test_host",
			dbUser:             "test_user",
			dbPassword:         "",
			streamId:           "user/111111-2222222-33333333/category/testtest",
			expectedError:      fmt.Errorf("DB_PASSWORD is not set"),
			expectedConfig:     feedly.DBConfig{Host: "test_host", User: "test_user", Password: ""},
		},
		{
			name:               "missing DB_USER and DB_PASSWORD",
			feedlyRefreshToken: "test_token",
			dbHost:             "test_host",
			dbUser:             "",
			dbPassword:         "",
			streamId:           "user/111111-2222222-33333333/category/testtest",
			expectedError:      fmt.Errorf("DB_USER is not set"),
			expectedConfig:     feedly.DBConfig{Host: "test_host", User: "", Password: ""},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Set up test environment variables
			os.Setenv("FEEDLY_REFRESH_TOKEN", test.feedlyRefreshToken)
			os.Setenv("DB_HOST", test.dbHost)
			os.Setenv("DB_USER", test.dbUser)
			os.Setenv("DB_PASSWORD", test.dbPassword)
			os.Setenv("STREAM_ID", test.streamId)
			// Call function being tested
			err := checkAndSetVariables()

			// Check results
			if err != nil && test.expectedError != nil {
				if err.Error() != test.expectedError.Error() {
					t.Errorf("checkEnvironmentVariables returned unexpected error for test case %s: expected %v, got %v", test.name, test.expectedError, err)
				}
			} else if (err != nil && test.expectedError == nil) || (err == nil && test.expectedError != nil) {
				t.Errorf("checkEnvironmentVariables returned unexpected error for test case %s: expected %v, got %v", test.name, test.expectedError, err)
			}

			if feedlyToken != test.feedlyRefreshToken {
				t.Errorf("checkEnvironmentVariables returned unexpected feedlyRefreshToken for test case %s: expected %v, got %v", test.name, test.feedlyRefreshToken, feedlyToken)
			}
			if dbConfig != test.expectedConfig {
				t.Errorf("checkEnvironmentVariables returned unexpected DB config for test case %s: expected %v, got %v", test.name, test.expectedConfig, dbConfig)
			}

			// Reset environment variables
			os.Unsetenv("FEEDLY_REFRESH_TOKEN")
			os.Unsetenv("DB_HOST")
			os.Unsetenv("DB_USER")
			os.Unsetenv("DB_PASSWORD")
			os.Unsetenv("STREAM_ID")

		})
	}
}
