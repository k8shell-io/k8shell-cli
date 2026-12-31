// Copyright 2026 The k8shell Authors.
// SPDX-License-Identifier: AGPL-3.0-only

package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	k8shell "github.com/k8shell-io/k8shell-go"
	"github.com/k8shell-io/k8shell/internal/table"
)

// fill returns a value with every field set.
func fill(t reflect.Type) reflect.Value {
	v := reflect.New(t).Elem()
	if t == reflect.TypeOf(time.Time{}) {
		return reflect.ValueOf(time.Date(2026, 1, 2, 3, 4, 0, 0, time.UTC))
	}
	switch t.Kind() {
	case reflect.String:
		v.SetString("x1")
	case reflect.Int, reflect.Int64:
		v.SetInt(7)
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Pointer:
		v.Set(reflect.New(t.Elem()))
		v.Elem().Set(fill(t.Elem()))
	case reflect.Slice:
		v.Set(reflect.Append(v, fill(t.Elem())))
	case reflect.Map:
		v.Set(reflect.MakeMap(t))
		v.SetMapIndex(fill(t.Key()), fill(t.Elem()))
	case reflect.Struct:
		for i := 0; i < t.NumField(); i++ {
			v.Field(i).Set(fill(t.Field(i).Type))
		}
	}
	return v
}

// checkColumns fails for a column that doesn't show a value that is set, for
// example because its field or the field's type is another one in the API.
func checkColumns[T any](t *testing.T, name string, cols []table.Col[T]) {
	t.Helper()
	item := fill(reflect.TypeFor[T]()).Interface().(T)
	out := capture(t, func() error { return table.Detail(table.New(false, true, true), cols, item) })
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != len(cols) {
		t.Errorf("%s: %d columns give\n%s", name, len(cols), out)
	}
	for i, line := range lines {
		_, value, _ := strings.Cut(line, ": ")
		value = strings.TrimSpace(value)
		if value == "-" || value == "" || strings.ContainsAny(value, "<[{") || strings.Contains(value, "0x") || value == "false" || value == "0 B" {
			t.Errorf("%s: %s shows %q", name, cols[i].Header, value)
		}
	}
}

func TestColumns(t *testing.T) {
	checkColumns(t, "organizations", orgColumns)
	checkColumns(t, "onboarding rules", onboardRuleColumns)
	checkColumns(t, "roles", roleColumns)
	checkColumns(t, "sessions", sessionColumns)
	checkColumns(t, "users", userColumns)
	checkColumns(t, "user", userDetailColumns)
	checkColumns(t, "capabilities", userCapabilitiesColumns)
	checkColumns(t, "credentials", userCredentialColumns)
	checkColumns(t, "tokens", userTokenColumns)
	checkColumns(t, "workspaces", workspaceColumns)
	checkColumns(t, "workspace", workspaceDetailColumns)
}

// capture returns what f writes to stdout.
func capture(t *testing.T, f func() error) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	done := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		done <- string(b)
	}()
	err = f()
	os.Stdout = old
	_ = w.Close()
	out := <-done
	if err != nil {
		t.Fatalf("%v, after %q", err, out)
	}
	return out
}

func TestCommands(t *testing.T) {
	var sent []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		path := strings.TrimPrefix(r.URL.RequestURI(), "/api/v1")
		sent = append(sent, strings.TrimSpace(fmt.Sprintf("%s %s %s", r.Method, path, b)))
		var out any = map[string]any{}
		switch {
		case strings.Contains(path, "/credentials?id="):
			out = []k8shell.UserCredential{{ID: 7, ServiceName: "http"}}
		case strings.HasSuffix(path, "/_query"):
			out = []k8shell.OnboardRule{{ID: 3, Action: "waitlist", UsernamePattern: "ann", Email: "a@x", Roles: []string{"dev"}, Priority: 5}}
		case strings.HasSuffix(path, "/approve"):
			w.WriteHeader(http.StatusAccepted)
			out = map[string]any{"approved": true, "onboarded": false, "message": "later"}
		case strings.HasPrefix(path, "/sessions"):
			out = []k8shell.SSHSession{}
		}
		_ = json.NewEncoder(w).Encode(out)
	}))
	defer srv.Close()
	config := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(config, []byte("current-context: t\ncontexts:\n  - {name: t, server: "+srv.URL+", token: tok, username: me}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		args string
		sent []string
		out  string
	}{
		{"user credential delete 7", []string{"GET /me/credentials?id=7", "DELETE /me/credentials/http/7"}, "7: deleted"},
		{"user credential set 7 --deactivate", []string{"GET /me/credentials?id=7", `PATCH /me/credentials/http/7 {"active":false}`}, "7: updated deactivated"},
		{"session list -n 5", []string{"GET /sessions?last_n=5&limit=5&username=me"}, "SESSION_ID"},
		{"org onboard-rule set 3 --org acme --priority 1", []string{
			`POST /organizations/acme/onboard-rules/_query {"page":{"limit":100,"offset":0}}`,
			`PATCH /organizations/acme/onboard-rules/3 {"action":"waitlist","email":"a@x","priority":1,"roles":["dev"],"usernamePattern":"ann"}`,
		}, "3: updated priority"},
		{"org onboard-rule approve 3 --org acme", []string{"POST /organizations/acme/onboard-rules/3/approve"}, "next login"},
		{"role set dev --org acme --description d", []string{`PATCH /organizations/acme/roles/dev {"description":"d"}`}, "dev: updated description"},
		{"user set ann --uid 5 --roles dev,ops", []string{`PATCH /users/ann/profile {"roles":["dev","ops"],"uid":5}`}, "ann: updated"},
	} {
		sent = nil
		rootCmd.SetArgs(append([]string{"--config", config, "--no-ansi"}, strings.Fields(c.args)...))
		out := capture(t, rootCmd.Execute)
		if !strings.Contains(out, c.out) {
			t.Errorf("%s says %q, want %q", c.args, out, c.out)
		}
		if !reflect.DeepEqual(sent, c.sent) {
			t.Errorf("%s sends\n%q\nwant\n%q", c.args, sent, c.sent)
		}
	}
}

func TestUserString(t *testing.T) {
	for want, u := range map[string]userString{
		"ann~pod=ann-1":                         {Username: "Ann ", Pod: "ann-1"},
		"ann~pod=ann-1+ns=ws":                   {Username: "ann", Pod: "ann-1", Namespace: "ws"},
		"ann~repo=acme%2Fapp":                   {Username: "ann", RepoOwner: "Acme", RepoName: "App"},
		"ann~repo=acme%2Fapp+ref=Feature%2Fone": {Username: "ann", RepoOwner: "acme", RepoName: "app", RepoRef: "Feature/one"},
	} {
		if got, err := u.encode(); err != nil || got != want {
			t.Errorf("%+v is %q, %v, want %q", u, got, err, want)
		}
	}
	if s, err := (userString{Pod: "ann-1"}).encode(); err == nil {
		t.Errorf("a user string without a user is %q", s)
	}
}
