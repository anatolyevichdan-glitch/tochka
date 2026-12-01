package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReadJSON(t *testing.T) {
	for _, test := range []struct {
		body, contentType string
		status            int
	}{
		{body: "{}", contentType: "application/json", status: 200},
		{body: "{}", contentType: "text/plain", status: 415},
		{body: "{}{}", contentType: "application/json", status: 400},
		{body: "{", contentType: "application/json", status: 400},
		{body: `{"secret":"example"}`, contentType: "application/json", status: 400},
		{body: `{"value":"` + strings.Repeat("x", 17000) + `"}`, contentType: "application/json", status: 413},
		{body: "{}" + strings.Repeat(" ", 17000), contentType: "application/json", status: 413},
	} {
		request := httptest.NewRequest("POST", "/api/appeals", strings.NewReader(test.body))
		request.Header.Set("Content-Type", test.contentType)
		reply := httptest.NewRecorder()
		var value struct {
			Value string `json:"value"`
		}
		ok := readJSON(reply, request, &value)
		if reply.Code != test.status || ok != (test.status == 200) {
			t.Fatalf("expected status %d, got %d", test.status, reply.Code)
		}
		if strings.Contains(reply.Body.String(), "example") {
			t.Fatal("error response exposed request contents")
		}
	}
}
