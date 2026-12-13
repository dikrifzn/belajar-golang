package belajar_golang_validation

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
)

func TestValidation(t *testing.T) {
	var validate *validator.Validate = validator.New()

	if validate == nil {
		t.Error("Validate is nil")
	}
}

func TestValidationVariable(t *testing.T) {
	validate := validator.New()
	user := "Dikri"

	err := validate.Var(user, "required")

	if err != nil {
		t.Error("Expected no error, but got:", err)
	}
}

func TestValidateTwoVariable(t *testing.T) {
	validate := validator.New()
	password := "123456"
	confirmPassword := "1234567"

	err := validate.VarWithValue(password, confirmPassword, "eqfield")

	if err != nil {
		fmt.Println(err.Error())
	}
}

func TestMultipleTag(t *testing.T) {
	validate := validator.New()
	var user string = "123"

	err := validate.Var(user, "required,number")

	if err != nil {
		fmt.Println(err.Error())
	}
}

func TestParameterTag(t *testing.T) {
	validate := validator.New()
	var user string = "12345"

	err := validate.Var(user, "required,numeric,min=5, max=10")

	if err != nil {
		fmt.Println(err.Error())
	}
}

func TestStructValidation(t *testing.T) {
	type User struct {
		Name     string `validate:"required"`
		Email    string `validate:"required,email"`
		Password string `validate:"required,min=6"`
	}

	validate := validator.New()
	user := User{
		Name:     "Dikri",
		Email:    "dikri@example.com",
		Password: "123456",
	}

	err := validate.Struct(user)

	if err != nil {
		fmt.Println(err.Error())
	}
}

func TestValidationError(t *testing.T) {
	type User struct {
		Name     string `validate:"required"`
		Email    string `validate:"required,email"`
		Password string `validate:"required,min=6"`
	}

	validate := validator.New()
	user := User{
		Name:     "Dikri",
		Email:    "dikri@example.com",
		Password: "123456",
	}

	err := validate.Struct(user)

	if err != nil {
		validationErrors := err.(validator.ValidationErrors)

		for _, fieldError := range validationErrors {
			fmt.Println("Error", fieldError.Field(), "with Error", fieldError.Error())
		}
	}
}

func TestStructCrossValidation(t *testing.T) {
	type User struct {
		Name            string `validate:"required"`
		Email           string `validate:"required,email"`
		Password        string `validate:"required,min=6"`
		confirmPassword string `validate:"required,eqfield=Password"`
	}

	validate := validator.New()
	user := User{
		Name:            "Dikri",
		Email:           "dikri@example.com",
		Password:        "123456",
		confirmPassword: "123456",
	}

	err := validate.Struct(user)

	if err != nil {
		fmt.Println(err.Error())
	}
}

func TestNestedStructValidation(t *testing.T) {

	type Address struct {
		City    string `validate:"required"`
		Country string `validate:"required"`
	}
	type User struct {
		Id       int     `validate:"required"`
		Name     string  `validate:"required"`
		Email    string  `validate:"required,email"`
		Address  Address `validate:"required"`
		Password string  `validate:"required,min=6"`
	}

	validate := validator.New()
	user := User{
		Id:    1,
		Name:  "Dikri",
		Email: "dikri@example.com",
		Address: Address{
			City:    "Jakarta",
			Country: "Indonesia",
		},
		Password: "123456",
	}

	err := validate.Struct(user)

	if err != nil {
		fmt.Println(err.Error())
	}
}
func TestCollectionStructValidation(t *testing.T) {

	type Address struct {
		City    string `validate:"required"`
		Country string `validate:"required"`
	}
	type User struct {
		Id       int       `validate:"required"`
		Name     string    `validate:"required"`
		Email    string    `validate:"required,email"`
		Address  []Address `validate:"required,dive"`
		Password string    `validate:"required,min=6"`
	}

	validate := validator.New()
	user := User{
		Id:    1,
		Name:  "Dikri",
		Email: "dikri@example.com",
		Address: []Address{
			{
				City:    "Jakarta",
				Country: "Indonesia",
			},
		},
		Password: "123456",
	}

	err := validate.Struct(user)

	if err != nil {
		fmt.Println(err.Error())
	}
}
func TestBasicCollectionStructValidation(t *testing.T) {

	type Address struct {
		City    string `validate:"required"`
		Country string `validate:"required"`
	}
	type User struct {
		Id       int       `validate:"required"`
		Name     string    `validate:"required"`
		Email    string    `validate:"required,email"`
		Address  []Address `validate:"required,dive"`
		Hobbies  []string  `validate:"required,dive,required"`
		Password string    `validate:"required,min=6"`
	}

	validate := validator.New()
	user := User{
		Id:    1,
		Name:  "Dikri",
		Email: "dikri@example.com",
		Address: []Address{
			{
				City:    "Jakarta",
				Country: "Indonesia",
			},
		},
		Hobbies:  []string{"Gaming", "Coding"},
		Password: "123456",
	}

	err := validate.Struct(user)

	if err != nil {
		fmt.Println(err.Error())
	}
}
func TestMapsCollectionStructValidation(t *testing.T) {
	type School struct {
		Name    string `validate:"required"`
		Address string `validate:"required"`
	}
	type Address struct {
		City    string `validate:"required"`
		Country string `validate:"required"`
	}
	type User struct {
		Id       int               `validate:"required"`
		Name     string            `validate:"required"`
		Email    string            `validate:"required,email"`
		Address  []Address         `validate:"required,dive"`
		Hobbies  []string          `validate:"required,dive,required"`
		Password string            `validate:"required,min=6"`
		Schools  map[string]School `validate:"dive,keys,required,min=2,endkeys,required"`
	}

	validate := validator.New()
	user := User{
		Id:    1,
		Name:  "Dikri",
		Email: "dikri@example.com",
		Address: []Address{
			{
				City:    "Jakarta",
				Country: "Indonesia",
			},
		},
		Hobbies:  []string{"Gaming", "Coding"},
		Password: "123456",
		Schools: map[string]School{
			"": {
				Name:    "School 1",
				Address: "Jl. Merdeka No. 1",
			},
		},
	}

	err := validate.Struct(user)

	if err != nil {
		fmt.Println(err.Error())
	}
}
func TestBasicMapsCollectionStructValidation(t *testing.T) {
	type School struct {
		Name    string `validate:"required"`
		Address string `validate:"required"`
	}
	type Address struct {
		City    string `validate:"required"`
		Country string `validate:"required"`
	}
	type User struct {
		Id       int               `validate:"required"`
		Name     string            `validate:"required"`
		Email    string            `validate:"required,email"`
		Address  []Address         `validate:"required,dive"`
		Hobbies  []string          `validate:"required,dive,required"`
		Password string            `validate:"required,min=6"`
		Schools  map[string]School `validate:"dive,keys,required,min=2,endkeys,required"`
		Wallets  map[string]int    `validate:"dive,keys,required,endkeys,required,gt=0"`
	}

	validate := validator.New()
	user := User{
		Id:    1,
		Name:  "Dikri",
		Email: "dikri@example.com",
		Address: []Address{
			{
				City:    "Jakarta",
				Country: "Indonesia",
			},
		},
		Hobbies:  []string{"Gaming", "Coding"},
		Password: "123456",
		Schools: map[string]School{
			"SD": {
				Name:    "School 1",
				Address: "Jl. Merdeka No. 1",
			},
		},
		Wallets: map[string]int{
			"BCA": 100000,
		},
	}

	err := validate.Struct(user)

	if err != nil {
		fmt.Println(err.Error())
	}
}

func TestAlias(t *testing.T) {
	validate := validator.New()
	validate.RegisterAlias("varchar", "required, max=255")

	type Seller struct {
		Name string `validate:"varchar"`
	}

	seller := Seller{
		Name: "Dikri",
	}

	err := validate.Struct(seller)
	if err != nil {
		fmt.Println(err.Error())
	}
}

func MustValidUsername(field validator.FieldLevel) bool {
	value, ok := field.Field().Interface().(string)
	if ok {
		if value != strings.ToUpper(value) {
			return false
		}
		if len(value) < 5 {
			return false
		}
	}
	return true
}

func TestCustomValidation(t *testing.T) {
	validate := validator.New()
	validate.RegisterValidation("mustvalidusername", MustValidUsername)

	type Seller struct {
		Username string `validate:"mustvalidusername"`
	}

	seller := Seller{
		Username: "DIKRI",
	}

	err := validate.Struct(seller)
	if err != nil {
		fmt.Println(err.Error())
	}
}

var regexNumber = regexp.MustCompile(`^[0-9]+$`)

func MustValidPin(field validator.FieldLevel) bool {
	length, err := strconv.Atoi(field.Param())
	if err != nil {
		return false
	}
	value := field.Field().String()
	if !regexNumber.MatchString(value) {
		return false
	}
	if len(value) != length {
		return false
	}
	return true
}

func TestCustomValidationWithParameter(t *testing.T) {
	validate := validator.New()
	validate.RegisterValidation("mustvalidpin", MustValidPin)

	type Seller struct {
		Pin string `validate:"mustvalidpin=6"`
	}

	seller := Seller{
		Pin: "123456",
	}
	err := validate.Struct(seller)
	if err != nil {
		fmt.Println(err.Error())
	}

}

func TestOrRuleValidation(t *testing.T) {
	type Login struct {
		Username string `validate:"required,email|numeric"`
	}

	request := Login{
		Username: "",
	}

	validate := validator.New()
	err := validate.Struct(request)
	if err != nil {
		fmt.Println(err.Error())
	}
}

func MustEqualsIgnoreCase(field validator.FieldLevel) bool {
	value, _, _, ok := field.GetStructFieldOK2()

	if !ok {
		return false
	}

	firstValue := field.Field().String()
	secondValue := strings.ToUpper(value.String())

	return firstValue == secondValue
}

func TestCrossFieldValidation(t *testing.T) {
	validate := validator.New()
	validate.RegisterValidation("equalsignorecase", MustEqualsIgnoreCase)

	type User struct {
		Name     string `validate:"required"`
		Username string `validate:"required, equalsignorecase=Email|equalsignorecase=Phone"`
		Email    string `validate:"required, email"`
		Phone    string `validate:"required, numeric"`
	}

	user := User{
		Name:     "Dikri",
		Username: "dikri",
		Email:    "dikri@example.com",
		Phone:    "1234567890",
	}
	err := validate.Struct(user)
	if err != nil {
		fmt.Println(err.Error())
	}
}

type RegisterRequest struct {
	Name            string `validate:"required"`
	Username        string `validate:"required"`
	Phone           string `validate:"required,numeric"`
	Email           string `validate:"required,email"`
	Password        string `validate:"required,min=6"`
	ConfirmPassword string `validate:"required,eqfield=Password"`
}

func MustValidRegisterRequest(field validator.StructLevel) {
	registerRequest := field.Current().Interface().(RegisterRequest)

	if registerRequest.Username == registerRequest.Email || registerRequest.Username == registerRequest.Phone {
		// success
	} else {
		// failed
		field.ReportError(registerRequest.Username, "Username", "Username", "username", "")
	}
}

func TestStructLevelValidation(t *testing.T) {
	validate := validator.New()
	validate.RegisterStructValidation(MustValidRegisterRequest, RegisterRequest{})

	registerRequest := RegisterRequest{
		Name:            "Dikri",
		Username:        "dikri",
		Phone:           "1234567890",
		Email:           "dikri@example.com",
		Password:        "password",
		ConfirmPassword: "password",
	}
	err := validate.Struct(registerRequest)
	if err != nil {
		fmt.Println(err.Error())
	}
}
