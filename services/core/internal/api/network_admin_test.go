package api

import (
	"encoding/json"
	"testing"
)

func TestStaffNetworkAuthorizationAndWrite(t *testing.T) {
	f := setupAuth(t, "")
	path := "/api/staff/network/lines"
	body := map[string]any{"code": "Q86", "name": "Staff test", "color": "#009988", "is_active": false}
	f.request(t, "GET", path, nil, nil, 401)
	f.request(t, "POST", path, body, nil, 401)
	f.request(t, "POST", "/api/auth/signup", authFields(testBuyer, testPassword), csrfHeaders(f.token(t)), 200)
	f.login(t, testBuyer)
	f.request(t, "GET", path, nil, nil, 403)
	f.request(t, "POST", path, body, csrfHeaders(f.token(t)), 403)
	f.request(t, "POST", "/api/auth/logout", nil, csrfHeaders(f.token(t)), 204)
	f.login(t, testStaff)
	f.request(t, "GET", path, nil, nil, 200)
	f.request(t, "POST", path, body, nil, 403)
	headers := csrfHeaders(f.token(t))
	f.request(t, "POST", path, map[string]any{"code": "BAD", "name": "Missing active", "color": "#009988"}, headers, 400)
	res := f.request(t, "POST", path, body, headers, 201)
	var line map[string]any
	if err := json.Unmarshal(res.Body.Bytes(), &line); err != nil {
		t.Fatal(err)
	}
	id := line["id"].(string)
	f.request(t, "POST", path, body, headers, 409)
	f.request(t, "PUT", path+"/missing", map[string]any{"name": "New", "color": "#009988", "is_active": false}, headers, 404)
	f.request(t, "PUT", path+"/"+id, map[string]any{"name": "Renamed", "color": "#009988", "is_active": false}, headers, 200)
}
