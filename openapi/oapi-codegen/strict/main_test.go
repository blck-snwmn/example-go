package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/blck-snwmn/example-go/openapi/oapi-codegen/strict/gen"
	"github.com/blck-snwmn/example-go/openapi/oapi-codegen/strict/server"
	"github.com/go-chi/chi/v5"
	"github.com/oapi-codegen/nullable"
)

var svURL string

func TestMain(m *testing.M) {
	svi := server.NewServer()

	handler := gen.NewStrictHandler(svi, nil)

	r := chi.NewRouter()

	gen.HandlerFromMux(handler, r)
	sv := httptest.NewServer(r)
	svURL = sv.URL

	m.Run()
}

func Test_GetUsers(t *testing.T) {
	client, err := gen.NewClient(svURL)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.GetUsers(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close() //nolint:errcheck // Closing response body on defer is standard practice

	if resp.StatusCode != 200 {
		t.Errorf("status code: %d", resp.StatusCode)
	}

	var users []gen.User
	err = json.NewDecoder(resp.Body).Decode(&users)
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 3 {
		t.Errorf("expected 3 users, got %d", len(users))
	}
}

func Test_GetUser(t *testing.T) {
	client, err := gen.NewClient(svURL)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.GetUserById(context.Background(), "1")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close() //nolint:errcheck // Closing response body on defer is standard practice

	if resp.StatusCode != 200 {
		t.Errorf("status code: %d", resp.StatusCode)
	}

	var user gen.User
	err = json.NewDecoder(resp.Body).Decode(&user)
	if err != nil {
		t.Fatal(err)
	}
	if user.Id != "1" {
		t.Errorf("expected user ID 1, got %s", user.Id)
	}
}

func Test_GetEmployees_Manager(t *testing.T) {
	t.Skip("uinon in gen.GetEmployees200JSONResponse{} is private")

	client, err := gen.NewClient(svURL)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.GetEmployees(context.Background(), "1")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close() //nolint:errcheck // Closing response body on defer is standard practice

	if resp.StatusCode != 200 {
		t.Errorf("status code: %d", resp.StatusCode)
	}

	var manager gen.Manager
	err = json.NewDecoder(resp.Body).Decode(&manager)
	if err != nil {
		t.Fatal(err)
	}
	if manager.Id != "1" {
		t.Errorf("expected manager ID 1, got %s", manager.Id)
	}
}

func Test_GetEmployees_Member(t *testing.T) {
	t.Skip("uinon in gen.GetEmployees200JSONResponse{} is private")

	client, err := gen.NewClient(svURL)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.GetEmployees(context.Background(), "2")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close() //nolint:errcheck // Closing response body on defer is standard practice

	if resp.StatusCode != 200 {
		t.Errorf("status code: %d", resp.StatusCode)
	}

	var member gen.Member
	err = json.NewDecoder(resp.Body).Decode(&member)
	if err != nil {
		t.Fatal(err)
	}
	if member.Id != "2" {
		t.Errorf("expected member ID 2, got %s", member.Id)
	}
}

// newCreateUserServer starts a server of its own, so users created here
// do not change what the other tests see.
func newCreateUserServer(t *testing.T) *gen.Client {
	t.Helper()
	r := chi.NewRouter()
	gen.HandlerFromMux(gen.NewStrictHandler(server.NewServer(), nil), r)
	sv := httptest.NewServer(r)
	t.Cleanup(sv.Close)
	client, err := gen.NewClient(sv.URL)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func Test_CreateUser(t *testing.T) {
	t.Run("created", func(t *testing.T) {
		client := newCreateUserServer(t)
		resp, err := client.CreateUser(context.Background(), gen.User{
			Id:    "4",
			Name:  "Dave",
			Email: "dave@example.com",
			Age:   nullable.NewNullableWithValue[int32](20),
		})
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close() //nolint:errcheck // Closing response body on defer is standard practice
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("status code: %d", resp.StatusCode)
		}

		got, err := client.GetUserById(context.Background(), "4")
		if err != nil {
			t.Fatal(err)
		}
		defer got.Body.Close() //nolint:errcheck // Closing response body on defer is standard practice
		if got.StatusCode != http.StatusOK {
			t.Fatalf("status code: %d", got.StatusCode)
		}
		var user gen.User
		if err := json.NewDecoder(got.Body).Decode(&user); err != nil {
			t.Fatal(err)
		}
		if user.Name != "Dave" || user.Email != "dave@example.com" || user.Age.MustGet() != 20 {
			t.Errorf("unexpected user: %+v", user)
		}
	})

	t.Run("created without age", func(t *testing.T) {
		client := newCreateUserServer(t)
		resp, err := client.CreateUser(context.Background(), gen.User{Id: "5", Name: "Eve", Email: "eve@example.com"})
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close() //nolint:errcheck // Closing response body on defer is standard practice
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("status code: %d", resp.StatusCode)
		}

		list, err := client.GetUsers(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		defer list.Body.Close() //nolint:errcheck // Closing response body on defer is standard practice
		if list.StatusCode != http.StatusOK {
			t.Fatalf("status code: %d", list.StatusCode)
		}
		var users []gen.User
		if err := json.NewDecoder(list.Body).Decode(&users); err != nil {
			t.Fatal(err)
		}
		if len(users) != 4 {
			t.Errorf("expected 4 users, got %d", len(users))
		}
	})

	t.Run("duplicate id", func(t *testing.T) {
		client := newCreateUserServer(t)
		resp, err := client.CreateUser(context.Background(), gen.User{Id: "1", Name: "Alice2", Email: "alice2@example.com"})
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close() //nolint:errcheck // Closing response body on defer is standard practice
		if resp.StatusCode != http.StatusConflict {
			t.Errorf("status code: %d", resp.StatusCode)
		}
	})

	t.Run("invalid json", func(t *testing.T) {
		client := newCreateUserServer(t)
		resp, err := client.CreateUserWithBody(context.Background(), "application/json", strings.NewReader("{"))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close() //nolint:errcheck // Closing response body on defer is standard practice
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("status code: %d", resp.StatusCode)
		}
	})
}
