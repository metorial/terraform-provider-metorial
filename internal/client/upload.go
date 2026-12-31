package client

import (
	"bytes"
	"errors"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"path"
)

type form struct {
	data        []byte
	contentType string
}

// Upload stores a file and returns its ID. The endpoint isn't in the spec, because it takes no JSON.
func (c *Client) Upload(name string, content []byte) (string, error) {
	buffer := &bytes.Buffer{}
	writer := multipart.NewWriter(buffer)

	fields := map[string]string{"purpose": "generic"}
	if c.instanceID != "" {
		fields["instance_id"] = c.instanceID
	}
	for field, value := range fields {
		if err := writer.WriteField(field, value); err != nil {
			return "", err
		}
	}

	contentType := mime.TypeByExtension(path.Ext(name))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", multipart.FileContentDisposition("file", name))
	header.Set("Content-Type", contentType)
	part, err := writer.CreatePart(header)
	if err != nil {
		return "", err
	}
	if _, err := part.Write(content); err != nil {
		return "", err
	}
	if err := writer.Close(); err != nil {
		return "", err
	}

	response, err := c.sendWithinLimit(Request{
		Method: http.MethodPost, Path: "/files", Body: form{data: buffer.Bytes(), contentType: writer.FormDataContentType()},
	})
	if err != nil {
		return "", err
	}
	file, _ := response.(map[string]any)
	id, _ := file["id"].(string)
	if id == "" {
		return "", errors.New("the API returned no ID for it")
	}
	return id, nil
}
