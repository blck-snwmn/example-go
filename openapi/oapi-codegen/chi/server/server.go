package server

import (
	"cmp"
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"

	"github.com/blck-snwmn/example-go/openapi/oapi-codegen/chi/gen"
	"github.com/oapi-codegen/nullable"
)

type user struct {
	ID    string
	Name  string
	Email string
	Age   *int32
}

var seedUsers = map[string]user{
	"1": {ID: "1", Name: "Alice", Email: "alice@example.com", Age: new(int32(30))},
	"2": {ID: "2", Name: "Bob", Email: "bob@example.com", Age: new(int32(40))},
	"3": {ID: "3", Name: "Charlie", Email: "charlie@example.com", Age: new(int32(50))},
}

func NewServer() gen.ServerInterface {
	return &server{users: maps.Clone(seedUsers)}
}

type server struct {
	mu    sync.RWMutex
	users map[string]user
}

// CreateUser implements gen.ServerInterface.
func (s *server) CreateUser(w http.ResponseWriter, r *http.Request) {
	var u gen.User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var age *int32
	if v, err := u.Age.Get(); err == nil {
		age = new(v)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[u.Id]; ok {
		w.WriteHeader(http.StatusConflict)
		return
	}
	s.users[u.Id] = user{ID: u.Id, Name: u.Name, Email: u.Email, Age: age}

	w.WriteHeader(http.StatusCreated)
}

// GetEmployees implements gen.ServerInterface.
func (s *server) GetEmployees(w http.ResponseWriter, r *http.Request, employeeId string) {
	switch employeeId {
	case "1":
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(gen.Manager{
			Department: "Engineering",
			Email:      "em@example.com",
			Id:         "1",
			Name:       "Alice",
			Teams:      []string{"team1", "team2"},
		})
	case "2":
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(gen.Member{
			Department: "Sales",
			Email:      "sales@example.com",
			Id:         "2",
			Name:       "Bob",
			Team:       "team_sales",
		})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// GetUserById implements ServerInterface.
func (s *server) GetUserById(w http.ResponseWriter, r *http.Request, userId string) {
	s.mu.RLock()
	user, ok := s.users[userId]
	s.mu.RUnlock()
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	result := gen.User{
		Id:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Age:   toNullableAge(user.Age),
	}

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(result)
}

// GetUsers implements ServerInterface.
func (s *server) GetUsers(w http.ResponseWriter, r *http.Request) {
	var result gen.Users
	s.mu.RLock()
	for _, user := range s.users {
		result = append(result, gen.User{
			Id:    user.ID,
			Name:  user.Name,
			Email: user.Email,
			Age:   toNullableAge(user.Age),
		})
	}
	s.mu.RUnlock()
	slices.SortFunc(result, func(a, b gen.User) int {
		return cmp.Or(
			strings.Compare(a.Id, b.Id),
		)
	})

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(result)
}

var _ gen.ServerInterface = (*server)(nil)

func toNullableAge(age *int32) nullable.Nullable[int32] {
	if age == nil {
		return nullable.NewNullNullable[int32]()
	}
	return nullable.NewNullableWithValue(*age)
}
