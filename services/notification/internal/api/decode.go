package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
)

// maxBodyBytes bounds request bodies; ours are a few hundred bytes.
const maxBodyBytes = 16 << 10

// decodeStrict decodes exactly one JSON object with no unknown fields (SUB-05). On failure it
// answers 400 and returns false.
func decodeStrict(c *gin.Context, dst any) bool {
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes))
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "request body too large or unreadable")
		return false
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "invalid JSON body: "+err.Error())
		return false
	}
	if dec.More() {
		writeError(c, http.StatusBadRequest, "invalid_request", "body must contain a single JSON object")
		return false
	}
	return true
}
