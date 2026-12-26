package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	_ "embed"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/mustache/v3"
	"github.com/stretchr/testify/assert"
)

var engine = mustache.New("./template", ".mustache")

var app = fiber.New(
	fiber.Config{
		Views: engine,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			c.Status(fiber.StatusInternalServerError)
			return c.SendString(err.Error())
		},
	})

func TestRoutingHelloWorld(t *testing.T) {
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	request := httptest.NewRequest("GET", "/", nil)
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Hello, World!", string(bytes))
}

func TestCtx(t *testing.T) {
	app.Get("/hello", func(c *fiber.Ctx) error {
		name := c.Query("name", "World") // Default value is "World" if the query parameter is not provided
		return c.SendString("Hello, " + name + "!")
	})

	request := httptest.NewRequest("GET", "/hello?name=Dikri", nil)
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Hello, Dikri!", string(bytes))

	request = httptest.NewRequest("GET", "/hello", nil)
	response, err = app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)

	bytes, err = io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Hello, World!", string(bytes))
}

func TestHeaderCookie(t *testing.T) {
	app.Get("/request", func(c *fiber.Ctx) error {
		name := c.Get("name", "World") // Default value is "World" if the header is not provided
		lastname := c.Cookies("lastname")
		return c.SendString("Hello, " + name + " " + lastname + "!")
	})

	request := httptest.NewRequest("GET", "/request?name=Dikri", nil)

	request.Header.Set("name", "Dikri")
	request.AddCookie(&http.Cookie{Name: "lastname", Value: "Fauzan"})
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Hello, Dikri Fauzan!", string(bytes))
}

func TestRouteParameter(t *testing.T) {
	app.Get("/users/:userId/orders/:orderId", func(c *fiber.Ctx) error {
		userId := c.Params("userId")
		orderId := c.Params("orderId")
		return c.SendString("User ID: " + userId + ", Order ID: " + orderId)
	})

	request := httptest.NewRequest("GET", "/users/eko/orders/123", nil)

	request.Header.Set("name", "Dikri")
	request.AddCookie(&http.Cookie{Name: "lastname", Value: "Fauzan"})
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "User ID: eko, Order ID: 123", string(bytes))
}

func TestFormRequest(t *testing.T) {
	app.Post("/form", func(c *fiber.Ctx) error {
		name := c.FormValue("name")
		return c.SendString("Hello, " + name + "!")
	})

	body := strings.NewReader("name=Dikri")
	request := httptest.NewRequest("POST", "/form", body)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Hello, Dikri!", string(bytes))
}

//go:embed source/example.txt
var examplefile []byte

func TestFormUpload(t *testing.T) {
	app.Post("/upload", func(c *fiber.Ctx) error {
		file, err := c.FormFile("file")
		if err != nil {
			return err
		}
		err = c.SaveFile(file, "./source/target/"+file.Filename)
		if err != nil {
			return err
		}
		return c.SendString("File uploaded successfully: " + file.Filename)
	})

	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)
	file, err := writer.CreateFormFile("file", "example.txt")
	assert.Nil(t, err)
	file.Write(examplefile)
	writer.Close()

	request := httptest.NewRequest("POST", "/upload", body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "File uploaded successfully: example.txt", string(bytes))

}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func TestRequestBody(t *testing.T) {
	app.Post("/login", func(c *fiber.Ctx) error {
		body := c.Body()

		reqest := new(LoginRequest)
		err := json.Unmarshal(body, reqest)
		if err != nil {
			return err
		}
		return c.SendString("Username: " + reqest.Username + ", Password: " + reqest.Password)
	})

	body := strings.NewReader(`{"username": "dikri", "password": "secret"}`)
	request := httptest.NewRequest("POST", "/login", body)
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Username: dikri, Password: secret", string(bytes))
}

type RegisterRequest struct {
	Username string `json:"username" xml:"username" form:"username"`
	Password string `json:"password" xml:"password" form:"password"`
	Name     string `json:"name" xml:"name" form:"name"`
}

func TestRequestBodyParser(t *testing.T) {
	app.Post("/register", func(c *fiber.Ctx) error {
		request := new(RegisterRequest)
		err := c.BodyParser(request)
		if err != nil {
			return err
		}
		return c.SendString("Regsiter Success " + request.Username)
	})
}

func TestRequestBodyParserJson(t *testing.T) {
	TestRequestBodyParser(t)

	body := strings.NewReader(`{"username": "dikri", "password": "secret", "name": "Dikri"}`)
	request := httptest.NewRequest("POST", "/register", body)
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Regsiter Success dikri", string(bytes))
}

func TestRequestBodyParserForm(t *testing.T) {
	TestRequestBodyParser(t)
	body := strings.NewReader("username=dikri&password=secret&name=Dikri")
	request := httptest.NewRequest("POST", "/register", body)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Regsiter Success dikri", string(bytes))
}

func TestRequestBodyParserXml(t *testing.T) {
	TestRequestBodyParser(t)
	body := strings.NewReader(`
	<RegisterRequest>
		<username>dikri</username>
		<password>secret</password>
		<name>Dikri</name>
	</RegisterRequest>`)

	request := httptest.NewRequest("POST", "/register", body)
	request.Header.Set("Content-Type", "application/xml")
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Regsiter Success dikri", string(bytes))
}

func TestResponseJson(t *testing.T) {
	app.Get("/json", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"username": "dikri",
			"password": "secret",
			"name":     "Dikri",
		})
	})

	request := httptest.NewRequest("GET", "/json", nil)
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)
}

func TestResponseJsonWithBody(t *testing.T) {
	app.Get("/json", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"username": "dikri",
			"password": "secret",
			"name":     "Dikri",
		})
	})

	request := httptest.NewRequest("GET", "/json", nil)
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)

	var body map[string]string
	err = json.Unmarshal(bytes, &body)
	assert.Nil(t, err)
	assert.Equal(t, map[string]string{
		"username": "dikri",
		"password": "secret",
		"name":     "Dikri",
	}, body)
}

func TestDownloadFile(t *testing.T) {
	app.Get("/download", func(c *fiber.Ctx) error {
		return c.Download("./source/example.txt", "example.txt")
	})
	request := httptest.NewRequest("GET", "/download", nil)
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)
	assert.Equal(t, `attachment; filename="example.txt"`, response.Header.Get("Content-Disposition"))
	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, examplefile, bytes)
}

func TestRoutingGroup(t *testing.T) {
	helloworld := func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	}

	api := app.Group("/api")
	api.Get("/hello", helloworld) // /api/hello
	api.Get("/world", helloworld) // /api/world

	web := app.Group("/web")
	web.Get("/hello", helloworld)
	web.Get("/world", helloworld)

	request := httptest.NewRequest("GET", "/api/hello", nil)
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Hello, World!", string(bytes))
}

func TestStaticFile(t *testing.T) {
	app.Static("/static", "./source")

	request := httptest.NewRequest("GET", "/static/example.txt", nil)
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, examplefile, bytes)
}

func TestErrorHandler(t *testing.T) {
	app.Get("/error", func(c *fiber.Ctx) error {
		return errors.New("something went wrong")
	})

	request := httptest.NewRequest("GET", "/error", nil)
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 500, response.StatusCode)
}

func TestViews(t *testing.T) {
	app.Get("/views", func(c *fiber.Ctx) error {
		return c.Render("index", fiber.Map{
			"Title": "My App",
		})
	})

	request := httptest.NewRequest("GET", "/views", nil)
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)
	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Contains(t, string(bytes), "<h1>My App</h1>")
}

func TestClient(t *testing.T) {
	client := fiber.AcquireClient()
	defer fiber.ReleaseClient(client)

	// Use the client to make requests
	agent := client.Get("https://example.com/")
	status, response, errors := agent.String()

	assert.Nil(t, errors)
	assert.Equal(t, 200, status)
	assert.Contains(t, response, "Example Domain")
}
