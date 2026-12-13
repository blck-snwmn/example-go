package server

import (
	"cmp"
	"context"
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

// usersMu guards users, which CreateUser changes while other requests read it.
var usersMu sync.RWMutex

var users = map[string]user{
	"1": {ID: "1", Name: "Alice", Email: "alice@example.com", Age: new(int32(30))},
	"2": {ID: "2", Name: "Bob", Email: "bob@example.com", Age: new(int32(40))},
	"3": {ID: "3", Name: "Charlie", Email: "charlie@example.com", Age: new(int32(50))},
}

func NewServer() gen.StrictServerInterface {
	return &server{}
}

type server struct{}

// CreateUser implements gen.StrictServerInterface.
func (s *server) CreateUser(ctx context.Context, request gen.CreateUserRequestObject) (gen.CreateUserResponseObject, error) {
	if request.Body == nil {
		return gen.CreateUser400Response{}, nil
	}
	u := *request.Body
	var age *int32
	if v, err := u.Age.Get(); err == nil {
		age = new(v)
	}

	usersMu.Lock()
	defer usersMu.Unlock()
	if _, ok := users[u.Id]; ok {
		return gen.CreateUser400Response{}, nil
	}
	users[u.Id] = user{ID: u.Id, Name: u.Name, Email: u.Email, Age: age}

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
	usersMu.RLock()
	user, ok := users[request.UserId]
	usersMu.RUnlock()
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
	usersMu.RLock()
	defer usersMu.RUnlock()
	for _, user := range users {
		result = append(result, gen.User{
			Id:    user.ID,
			Name:  user.Name,
			Email: user.Email,
			Age:   toNullableAge(user.Age),
		})
	}
	slices.SortFunc(result, func(a, b gen.User) int {
		return cmp.Or(
			strings.Compare(a.Id, b.Id),
		)
	})

	return gen.GetUsers200JSONResponse(result), nil
}

var _ gen.StrictServerInterface = (*server)(nil)

// toNullableAge returns a null age when a user was created without one.
func toNullableAge(age *int32) nullable.Nullable[int32] {
	if age == nil {
		return nullable.NewNullNullable[int32]()
	}
	return nullable.NewNullableWithValue(*age)
}
