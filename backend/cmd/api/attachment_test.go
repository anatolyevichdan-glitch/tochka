package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"testing"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/appeals"
)

func TestPrivateAttachment(t *testing.T) {
	server, pool := testAPI(t)
	store := appeals.Store{Pool: pool}
	created, err := store.Create(context.Background(), appeals.Input{Category: "other", Description: "Synthetic attachment test"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Exec(context.Background(), "DELETE FROM appeals WHERE id=$1", created.Appeal.ID) })
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "synthetic.pdf")
	if err != nil {
		t.Fatal(err)
	}
	part.Write([]byte("%PDF-1.4\nSynthetic document"))
	writer.Close()
	req, err := http.NewRequest("POST", server.URL+"/api/appeals/attachments", &body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+created.TrackingNumber)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var attachment appeals.Attachment
	if err = json.NewDecoder(response.Body).Decode(&attachment); err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != 201 {
		t.Fatalf("upload failed: %d", response.StatusCode)
	}
	request := func(number string) (int, string) {
		t.Helper()
		req, _ := http.NewRequest("GET", server.URL+"/api/appeals/attachments/"+attachment.ID, nil)
		req.Header.Set("Authorization", "Bearer "+number)
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		if r.Header.Get("Cache-Control") != "no-store" {
			t.Fatal("private attachment can be cached")
		}
		return r.StatusCode, string(data)
	}
	status, data := request(created.TrackingNumber)
	if status != 200 || data != "%PDF-1.4\nSynthetic document" {
		t.Fatal("attachment cannot be downloaded")
	}
	if status, _ = request("invalid"); status != 404 {
		t.Fatal("attachment exposed without secret")
	}
	_, operator := testEmployee(t, pool, "operator")
	status, _ = staffRequest(t, server.URL, "GET", "/api/staff/appeals/"+created.Appeal.ID+"/attachments", "", operator)
	if status != 403 {
		t.Fatal("operator can access attachments")
	}
}
