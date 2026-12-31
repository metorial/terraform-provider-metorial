package client

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUpload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		// The API only reads names in quotes.
		if !strings.Contains(string(raw), `name="file"; filename="a \"b\".png"`) {
			t.Errorf("the form is %q", raw)
		}
		r.Body = io.NopCloser(strings.NewReader(string(raw)))
		file, _, err := r.FormFile("file")
		if err != nil {
			t.Error(err)
			return
		}
		content, _ := io.ReadAll(file)
		if string(content) != "\x00\xff" || r.FormValue("purpose") != "generic" || r.FormValue("instance_id") != "ins_1" {
			t.Errorf("got %q for %v", content, r.Form)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"fil_1"}`))
	}))
	defer server.Close()

	client, err := New(Config{APIKey: "metorial_sk_test", APIHost: server.URL, InstanceID: "ins_1"})
	if err != nil {
		t.Fatal(err)
	}
	id, err := client.Upload(`a "b".png`, []byte("\x00\xff"))
	if err != nil || id != "fil_1" {
		t.Fatalf("got %q, %v", id, err)
	}
}
