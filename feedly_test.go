package feedly

import (
	"fmt"
	"log"
	"testing"
	"time"
)

func TestGetFeedlyToken(t *testing.T) {
	// Set up test environment
	// os.Setenv("FEEDLY_REFRESH_TOKEN", "")
	// defer os.Unsetenv("FEEDLY_REFRESH_TOKEN")

	// Create a new Auth object
	auth := &Auth{}

	// Call GetFeedlyToken to retrieve the access token
	err := auth.getFeedlyToken()
	if err != nil {
		t.Errorf("GetFeedlyToken returned an error: %v", err)
	}

	// Verify that the access token is not empty
	if auth.AccessToken == "" {
		t.Errorf("GetFeedlyToken returned an empty access token")
	}

	log.Println(auth.AccessToken)
}

func TestGetFeedAndDecodeJson(t *testing.T) {
	// Set up test environment
	// Set newerThan1dayago to 1 day ago with Unix milliseconds
	newerThan1dayago := time.Now().AddDate(0, 0, -1).UnixMilli()
	newerThan2daysago := time.Now().AddDate(0, 0, -2).UnixMilli()

	tests := []struct {
		stream        Stream
		expectedError error
	}{
		{
			stream: Stream{
				Id:        "user/74e9020a-023e-4f96-a2e8-be593877dd48/category/TechNetブログ",
				MaxItems:  250,
				NewerThan: newerThan1dayago,
			},
		},
		{
			stream: Stream{
				Id:           "",
				MaxItems:     10,
				NewerThan:    newerThan1dayago,
				Continuation: "",
			},
			expectedError: fmt.Errorf("stream ID cannot be empty"),
		},
		{
			stream: Stream{
				Id:           "user/74e9020a-023e-4f96-a2e8-be593877dd48/category/TechNetブログ",
				MaxItems:     50,
				NewerThan:    newerThan2daysago,
				Continuation: "",
			},
		},
	}

	for _, test := range tests {
		err := test.stream.GetFeedAndDecodeJson("")
		if test.expectedError != nil && err == nil {
			t.Errorf("GetFeedAndDecodeJson did not return an error")
		} else if err != nil && err.Error() != test.expectedError.Error() {
			t.Errorf("GetFeedAndDecodeJson returned an unexpected error: expected %v, got %v", test.expectedError, err)
		}
	}
}
