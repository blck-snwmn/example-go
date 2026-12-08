package server

import (
	"cmp"
	"context"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"

	"github.com/blck-snwmn/example-go/openapi/oapi-codegen/strict/gen"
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

func NewServer() gen.StrictServerInterface {
	return &server{users: maps.Clone(seedUsers)}
}

type server struct {
	mu    sync.RWMutex
	users map[string]user
}

// createUser409Response is returned when a user with the same ID exists.
// openapi.yaml lists no 409 for createUser, so the generator makes no type for it.
type createUser409Response struct{}

func (createUser409Response) VisitCreateUserResponse(w http.ResponseWriter) error {
	w.WriteHeader(http.StatusConflict)
	return nil
}

// CreateUser implements gen.StrictServerInterface.
// A body that is not valid JSON is answered with 400 by the generated strict handler.
func (s *server) CreateUser(ctx context.Context, request gen.CreateUserRequestObject) (gen.CreateUserResponseObject, error) {
	u := request.Body
	if u == nil {
		return gen.CreateUser400Response{}, nil
	}

	var age *int32
	if v, err := u.Age.Get(); err == nil {
		age = new(v)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[u.Id]; ok {
		return createUser409Response{}, nil
	}
	s.users[u.Id] = user{ID: u.Id, Name: u.Name, Email: u.Email, Age: age}

	return gen.CreateUser201Response{}, nil
}

// GetEmployees implements gen.StrictServerInterface.
func (s *server) GetEmployees(ctx context.Context, request gen.GetEmployeesRequestObject) (gen.GetEmployeesResponseObject, error) {
	// switch request.EmployeeId {
	// case "1":
	// 	_ = json.NewEncoder(w).Encode(gen.Manager{
	// 		Department: "Engineering",
	// 		Email:      "em@example.com",
	// 		Id:         "1",
	// 		Name:       "Alice",
	// 		Teams:      []string{"team1", "team2"},
	// 	})
	// 	return gen.GetEmployees200JSONResponse{}, nil
	// case "2":
	// 	m := gen.Member{
	// 		Department: "Sales",
	// 		Email:      "sales@example.com",
	// 		Id:         "2",
	// 		Name:       "Bob",
	// 		Team:       "team_sales",
	// 	}
	// 	raw, err := json.Marshal(m)
	// 	if err != nil {
	// 		return nil, err
	// 	}

	// 	return gen.GetEmployees200JSONResponse{}, nil
	// default:
	// }
	//
	// uinon in gen.GetEmployees200JSONResponse{} is Private field
	return gen.GetEmployees400Response{}, nil
}

// GetUserById implements gen.StrictServerInterface.
func (s *server) GetUserById(ctx context.Context, request gen.GetUserByIdRequestObject) (gen.GetUserByIdResponseObject, error) {
	s.mu.RLock()
	user, ok := s.users[request.UserId]
	s.mu.RUnlock()
	if !ok {
		return gen.GetUserById404Response{}, nil
	}
	result := gen.User{
		Id:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Age:   toNullableAge(user.Age),
	}
	return gen.GetUserById200JSONResponse(result), nil
}

// GetUsers implements gen.StrictServerInterface.
func (s *server) GetUsers(ctx context.Context, request gen.GetUsersRequestObject) (gen.GetUsersResponseObject, error) {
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

	return gen.GetUsers200JSONResponse(result), nil
}

var _ gen.StrictServerInterface = (*server)(nil)

func toNullableAge(age *int32) nullable.Nullable[int32] {
	if age == nil {
		return nullable.NewNullNullable[int32]()
	}
	return nullable.NewNullableWithValue(*age)
}
