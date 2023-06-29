package feedly

import (
	"fmt"
	"testing"
)

func TestBuildUrl(t *testing.T) {
	tests := []struct {
		stream      Stream
		expectedUrl string
		expectedErr error
	}{
		{
			stream: Stream{
				Id:        "user/74e9020a-023e-4f96-a2e8-be593877dd48/category/TechNetブログ",
				MaxItems:  10,
				NewerThan: 1640995200000,
			},
			expectedUrl: "https://cloud.feedly.com/v3/streams/contents?count=10&newerThan=1640995200000&streamId=user%2F74e9020a-023e-4f96-a2e8-be593877dd48%2Fcategory%2FTechNet%E3%83%96%E3%83%AD%E3%82%B0",
			expectedErr: nil,
		},
		{
			stream: Stream{
				Id:           "",
				MaxItems:     10,
				NewerThan:    1640995200000,
				Continuation: "abc123",
			},
			expectedUrl: "",
			expectedErr: fmt.Errorf("stream ID cannot be empty"),
		},
		{
			stream: Stream{
				Id:           "user/74e9020a-023e-4f96-a2e8-be593877dd48/category/TechNetブログ",
				MaxItems:     10,
				NewerThan:    1640995200000,
				Continuation: "abc123",
			},
			expectedUrl: "https://cloud.feedly.com/v3/streams/contents?continuation=abc123&count=10&newerThan=1640995200000&streamId=user%2F74e9020a-023e-4f96-a2e8-be593877dd48%2Fcategory%2FTechNet%E3%83%96%E3%83%AD%E3%82%B0",
			expectedErr: nil,
		},
	}

	for _, test := range tests {
		url, err := test.stream.buildUrl(test.stream.Continuation)
		if err != nil && err.Error() != test.expectedErr.Error() {
			t.Errorf("buildUrl returned an unexpected error: expected %v, got %v", test.expectedErr, err)
		}
		if url != test.expectedUrl {
			t.Errorf("buildUrl returned an incorrect URL: expected %s, got %s", test.expectedUrl, url)
		}
	}
}
